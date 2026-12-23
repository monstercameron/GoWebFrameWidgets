// Checks that charts keep their marks while the data changes, in Chromium under a
// strict CSP with a nonce: every mark stays the same element, moves from where it is
// to its new place and ends where a new chart draws it; a new amount for each frame
// of a drag mounts nothing; reduced motion, MotionNone, a resize and another number of
// points jump; and the keyboard position, the focus, the tooltip, the legend and
// right-to-left pages go on working. With SHOTS=<dir> it also writes screenshots.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-chartmotion-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./chartmotion"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Chart motion</title><div id="app"></div><script src="/exec.js" nonce="n1"></script><script src="/boot.js" nonce="n1"></script>'
const boot = 'const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec], "/boot.js": ["text/javascript", boot] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'nonce-n1'; img-src 'self' data:" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []
const slow = +process.env.SLOW || 1 // slows the page down, to look for tests that depend on time

// What the tests use inside the page.
const tools = () => {
  // Every line that drew itself in, and from which side.
  window.drawn = []
  document.addEventListener("animationstart", e => { if (/fw-draw/.test(e.animationName)) drawn.push([e.target.closest("[data-chart]").id, e.target.dataset.enter]) }, true)
  const frame = () => new Promise(requestAnimationFrame)
  const plot = id => document.querySelector("#" + id + "-plot > svg")
  const shapes = id => [...plot(id).children[0].querySelectorAll("*")]
  window.t = {
    frame, plot, shapes,
    // The drawing, an element to a line, without what only the first render has and
    // without the ids.
    drawing(id) {
      const line = e => e.nodeName + [...e.attributes].filter(a => a.name !== "data-enter" && a.name !== "data-fw-owner").map(a => " " + a.name + "=" + a.value.replaceAll(id + "-", "X-")).sort().join("") + (e.children.length ? "" : " " + e.textContent)
      return [plot(id).children[0], plot(id).children[1]].flatMap(g => [...g.querySelectorAll("*")].map(line)).join("\n")
    },
    amount(v) {
      const e = document.querySelector("#amount")
      e.value = v
      e.dispatchEvent(new Event("input", { bubbles: true }))
    },
    click(id) { document.querySelector("#" + id).click() },
    // Waits until the drawing has been the same for some frames.
    async rest(id) {
      for (let last = "", same = 0; same < 8;) {
        const now = t.drawing(id)
        same = now === last ? same + 1 : 0
        last = now
        await frame()
      }
    },
    // The drawing in every frame from a change to rest.
    async film(id, change) {
      const out = [t.drawing(id)]
      change()
      for (let same = 0; same < 12;) {
        const now = t.drawing(id)
        if (now === out.at(-1)) same++
        else { out.push(now); same = 0 }
        await frame()
      }
      return out
    },
  }
}

const names = ["line", "smooth", "marks", "area", "scatter", "spark", "bar", "stacked", "rows", "histogram", "combo", "waterfall", "range", "box", "candles", "pie", "radar", "funnel", "treemap", "sankey", "heat"]

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const open = async (query, { still, ...options } = {}) => {
    const context = await browser.newContext({ viewport: { width: 1000, height: 900 }, reducedMotion: "no-preference", ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:|Content Security Policy/.test(msg.text())) errors.push(query + ": " + msg.text())
    })
    await page.addInitScript(tools)
    if (still) await page.addInitScript(() => {
      const sheet = new CSSStyleSheet()
      sheet.replaceSync("[data-enter] { animation: none !important }")
      document.adoptedStyleSheets.push(sheet)
    })
    if (slow > 1) await (await context.newCDPSession(page)).send("Emulation.setCPUThrottlingRate", { rate: slow })
    await page.goto(origin + "/?" + query)
    await page.waitForFunction(() => window.__FW_WASM_READY__ && document.querySelector("#amount"), null, { timeout: 30000 })
    if (!/hidden/.test(query)) await settled(page)
    return page
  }
  // Waits until every chart has its width and the end of its entrance: no animation is
  // left, and nothing that could play one again.
  const settled = page => page.waitForFunction(() => {
    const plots = [...document.querySelectorAll('[data-chart] [id$="-plot"]')]
    return !document.getAnimations().length && !document.querySelector("g[data-enter]") && plots.every(p => Math.abs(p.querySelector("svg").viewBox.baseVal.width - p.clientWidth) <= 1)
  }).catch(async e => {
    const left = await page.evaluate(() => [...document.querySelectorAll("g[data-enter]")].map(g => g.closest("[data-chart]").id + ": " + g.getAnimations().length + " animations"))
    throw new Error("the entrance does not end: " + JSON.stringify(left), { cause: e })
  })
  const close = page => page.context().close()
  // Compares a chart with one that is mounted from the same data.
  const likeNew = async (page, id, why) => {
    await page.evaluate(id => t.rest(id), id)
    await page.evaluate(() => t.click("copy"))
    await page.waitForFunction(id => document.querySelector("#" + id + "-new-plot > svg") && Math.abs(t.plot(id + "-new").viewBox.baseVal.width - t.plot(id).viewBox.baseVal.width) < 1, id)
    const [got, want] = await page.evaluate(async id => { await t.rest(id + "-new"); return [t.drawing(id), t.drawing(id + "-new")] }, id)
    const [a, b] = [got.split("\n"), want.split("\n")], i = a.findIndex((l, i) => l !== b[i])
    assert.ok(got === want, id + ": " + why + " is not what a new chart draws; line " + i + " of " + a.length + " and " + b.length + ":\n" + a[i] + "\n" + b[i])
    await page.evaluate(() => t.click("copy"))
  }

  // Every chart: the same elements, a motion, and the end of a new chart.
  for (const id of names) {
    const page = await open("points=12&only=" + id)
    const r = await page.evaluate(async id => {
      const svg = t.plot(id), before = t.shapes(id)
      const film = await t.film(id, () => t.amount(45))
      const after = t.shapes(id), own = svg.querySelector("[data-own]")
      return { svg: svg === t.plot(id), kept: after.filter(e => before.includes(e)).length, was: before.length, now: after.length, frames: film.length, first: film[1] === film.at(-1),
        svgOnly: [...svg.querySelectorAll("*")].every(e => e.namespaceURI === "http://www.w3.org/2000/svg"), own: own && own.getBoundingClientRect().width }
    }, id)
    assert.ok(r.svg, id + ": the svg was mounted again")
    assert.ok(r.svgOnly, id + ": an element is not SVG")
    // Only ticks may come and go, because the axis shows other values.
    assert.ok(r.kept >= Math.min(r.was, r.now) - 6 && r.kept > 3, id + ": kept " + r.kept + " of " + r.was)
    assert.ok(r.frames > 5 && !r.first, id + ": no motion, " + r.frames + " drawings")
    if (id === "marks") assert.ok(r.own > 5, "marks: the application's drawing is not drawn")
    await likeNew(page, id, "the end")
    await page.evaluate(async id => { t.click("more"); await t.rest(id); t.click("fewer"); t.click("fewer") }, id)
    await likeNew(page, id, "other points")
    await page.evaluate(async id => { t.click("clear"); await t.rest(id); t.click("clear") }, id)
    await likeNew(page, id, "data after none")
    await page.evaluate(async () => { t.click("hide"); t.amount(70); await t.frame(); t.amount(80); await t.frame(); t.click("hide") })
    await likeNew(page, id, "data while hidden")
    await close(page)
  }

  // A line goes the short way, and a change of aim starts where the line is.
  {
    const page = await open("points=24&only=line")
    const r = await page.evaluate(async () => {
      const paths = () => [...t.plot("line").querySelectorAll("g[data-s] path")].filter(p => getComputedStyle(p).fill === "none" && p.getAttribute("d").length > 60)
      const last = () => +paths()[0].getAttribute("d").split(/[ ,]/).at(-1)
      const y = [last()], el = paths()[0]
      t.amount(60)
      for (let i = 0; i < 6; i++) { await t.frame(); y.push(last()) }
      const turn = last()
      t.amount(20)
      const same = last()
      await t.frame(); await t.frame()
      const next = last()
      await t.rest("line")
      return { y, turn, same, next, end: last(), el: el === paths()[0] }
    })
    assert.ok(r.el, "the line is another element")
    assert.ok(r.y.at(-1) !== r.y[0], "the line did not move in six frames")
    const steps = r.y.slice(1).map((v, i) => v - r.y[i]).filter(Math.abs)
    assert.ok(steps.every(s => Math.sign(s) === Math.sign(steps[0])), "the line goes back and forth: " + r.y)
    assert.ok(Math.abs(r.same - r.turn) < Math.abs(r.end - r.turn) / 2 + 1e-6 && Math.abs(r.next - r.turn) < Math.abs(r.end - r.turn), "a new aim jumps: " + JSON.stringify(r))
    // A slider: one amount for each frame. Nothing is made or taken away but ticks.
    const drag = await page.evaluate(async () => {
      let made = 0, seen = new Set()
      const watch = new MutationObserver(list => { for (const m of list) for (const n of m.addedNodes) if (!["text", "line"].includes(n.nodeName) && n.nodeType === 1) made++ })
      watch.observe(document.querySelector("#line"), { childList: true, subtree: true })
      const svg = t.plot("line")
      for (let i = 0; i < 120; i++) { t.amount(20 + i / 2); await t.frame(); seen.add(t.drawing("line")) }
      watch.disconnect()
      return { made, seen: seen.size, svg: svg === t.plot("line") }
    })
    assert.ok(drag.svg && drag.made === 0, "a drag mounted " + drag.made + " elements")
    assert.ok(drag.seen > 60, "a drag drew only " + drag.seen + " frames of 120")
    await likeNew(page, "line", "a drag")
    // A resize puts everything in its place at once.
    await page.setViewportSize({ width: 600, height: 900 })
    await page.waitForFunction(() => t.plot("line").viewBox.baseVal.width < 620 && Math.abs(t.plot("line").viewBox.baseVal.width - t.plot("line").parentNode.clientWidth) <= 1)
    const wide = await page.evaluate(async () => { const a = t.drawing("line"); await t.frame(); await t.frame(); return a === t.drawing("line") })
    assert.ok(wide, "a resize moves the marks")
    // So does another number of points.
    const count = await page.evaluate(() => t.film("line", () => t.click("fewer")).then(f => f.length))
    assert.ok(count <= 3, "a line with other points took " + count + " drawings")
    await close(page)
  }

  // A chart that leaves in the middle of a motion takes it along, and what the
  // application draws does not pile up.
  {
    const page = await open("points=12&only=marks")
    const own = await page.evaluate(async () => {
      for (let i = 0; i < 5; i++) {
        t.click("copy"); await t.frame(); await t.frame()
        t.amount(20 + 10 * i); await t.frame(); await t.frame()
        t.click("copy"); await t.frame()
      }
      await t.rest("marks")
      return [document.querySelectorAll("#marks-new").length, t.plot("marks").querySelectorAll("[data-own]").length, t.plot("marks").querySelectorAll("[data-mark]").length]
    })
    assert.deepEqual(own, [0, 1, 2])
    await likeNew(page, "marks", "after copies came and went")
    await close(page)
  }

  // Bars go with their keys.
  {
    const page = await open("points=6&only=bar,rows,candles")
    const r = await page.evaluate(async () => {
      const bars = () => t.shapes("bar").filter(e => e.tagName === "rect" && e.hasAttribute("data-selected"))
      const before = bars(), at = before.map(e => +e.getAttribute("x"))
      const film = await t.film("bar", () => t.click("reverse"))
      const after = bars()
      return { kept: before.every(e => after.includes(e)), frames: film.length, was: at[0], now: +before[0].getAttribute("x"), last: Math.max(...at) }
    })
    assert.ok(r.kept && r.frames > 5, "the bars were made again: " + JSON.stringify(r))
    assert.ok(r.now > r.was && r.now > r.last - 100, "the first bar did not go to the end: " + JSON.stringify(r))
    await likeNew(page, "bar", "another order")
    await close(page)
  }

  // Where there is to be no motion, the first drawing is the last one.
  for (const [query, options] of [["", { reducedMotion: "reduce" }], ["&motion=none", {}]]) {
    const page = await open("points=12&only=line,bar,pie,marks" + query, options)
    for (const id of ["line", "bar", "pie", "marks"]) {
      const r = await page.evaluate(async id => {
        const svg = t.plot(id)
        const film = await t.film(id, () => t.amount(+document.querySelector("#amount").value + 10))
        return { frames: film.length, svg: svg === t.plot(id), animations: document.querySelector("#" + id).getAnimations({ subtree: true }).length }
      }, id)
      assert.ok(r.svg && r.frames === 2 && r.animations === 0, id + query + " moves: " + JSON.stringify(r))
    }
    if (options.reducedMotion) {
      // Asking for less motion in the middle of one ends it.
      await page.emulateMedia({ reducedMotion: "no-preference" })
      await page.evaluate(async () => { t.amount(99); await t.frame(); await t.frame() })
      await page.emulateMedia({ reducedMotion: "reduce" })
    }
    await likeNew(page, "line", "no motion" + query)
    await close(page)
  }

  // The keyboard position, what is announced, the tooltip, the focus and the legend.
  {
    const page = await open("points=12&only=line,share")
    await page.locator("#line-plot").focus()
    await page.keyboard.press("Home")
    for (let i = 0; i < 3; i++) await page.keyboard.press("ArrowRight")
    const at = () => page.evaluate(() => {
      const layer = t.plot("line").children[2], dot = layer.querySelector("circle"), points = [...t.plot("line").querySelectorAll('g[data-s="1"] path[data-on]')]
      const box = points[3].getBBox()
      return { on: layer.dataset.on, x: +dot.getAttribute("cx"), y: +dot.getAttribute("cy"), px: box.x + box.width / 2, py: box.y + box.height / 2, say: document.querySelector("#line [role=status]").textContent,
        tip: [...layer.querySelectorAll("text")].map(e => e.textContent).join(" "), focus: document.activeElement.id }
    })
    const before = await at()
    assert.ok(before.on === "true" && Math.abs(before.y - before.py) < 0.6, "the dot is off its point: " + JSON.stringify(before))
    await page.evaluate(async () => { t.amount(90); for (let i = 0; i < 4; i++) await t.frame() })
    const mid = await at()
    assert.ok(Math.abs(mid.y - mid.py) < 0.6 && Math.abs(mid.x - mid.px) < 0.6, "the dot does not go with its point: " + JSON.stringify(mid))
    await page.evaluate(() => t.rest("line"))
    const after = await at()
    assert.ok(after.on === "true" && after.focus === "line-plot" && Math.abs(after.y - after.py) < 0.6 && after.y !== before.y, JSON.stringify(after))
    assert.notEqual(after.say, before.say)
    assert.equal(mid.tip, after.tip, "the tooltip waits for the motion")
    assert.ok(after.say.includes(after.tip.split(" ").at(-1)), after.say + " and " + after.tip)
    // The legend takes a series away and brings it back.
    await page.locator("#line-legend-1").focus()
    await page.keyboard.press("Enter")
    await page.waitForFunction(() => t.plot("line").querySelectorAll('g[data-s="2"]').length === 0)
    await page.evaluate(() => t.amount(40))
    await page.keyboard.press("Enter")
    await page.waitForFunction(() => t.plot("line").querySelectorAll('g[data-s="2"]').length > 0)
    assert.equal(await page.evaluate(() => document.activeElement.id), "line-legend-1")
    await likeNew(page, "line", "a series that came back")
    // The strip of a ShareBar keeps its parts, and its buttons keep the focus.
    await page.locator("#share-pick-1").focus()
    const share = await page.evaluate(async () => {
      const parts = () => [...document.querySelectorAll('#share > div[aria-hidden="true"] > span')], before = parts(), width = before.map(e => e.getBoundingClientRect().width), text = document.activeElement.textContent
      t.amount(100)
      await t.frame()
      // The transitions are stopped half way, so that a slow machine sees the same.
      const ways = before.flatMap(e => e.getAnimations()).filter(a => a.transitionProperty === "flex-basis")
      for (const a of ways) { a.pause(); a.currentTime = a.effect.getComputedTiming().duration / 2 }
      const mid = before.map(e => e.getBoundingClientRect().width)
      for (const a of ways) a.finish()
      return { kept: parts().every((e, i) => e === before[i]) && before.length === 5, width, mid, end: before.map(e => e.getBoundingClientRect().width), focus: document.activeElement.id, changed: text !== document.activeElement.textContent }
    })
    assert.ok(share.kept && share.focus === "share-pick-1" && share.changed, "ShareBar: " + JSON.stringify(share))
    assert.ok(share.mid.some((w, i) => Math.abs(w - share.width[i]) > 0.01 && Math.abs(w - share.end[i]) > 0.1), "ShareBar jumps: " + JSON.stringify(share))
    await close(page)
  }

  // Another cell in the middle of a motion has the dot, the crosshair and the tooltip
  // at once, by keyboard and by pointer, and keeps them.
  for (const by of ["keyboard", "pointer"]) {
    const page = await open("points=12&only=line")
    await page.locator("#line-plot").focus()
    await page.keyboard.press("Home")
    const r = await page.evaluate(async by => {
      const layer = t.plot("line").children[2], dot = layer.querySelector("circle"), cross = layer.querySelector("line")
      const markers = [...t.plot("line").querySelectorAll('g[data-s="1"] path[data-on]')], to = markers[6].getBBox(), x = to.x + to.width / 2
      t.amount(90)
      for (let i = 0; i < 3; i++) await t.frame()
      if (by === "keyboard") document.querySelector("#line-plot").dispatchEvent(new KeyboardEvent("keydown", { key: "End", bubbles: true, cancelable: true }))
      else {
        const box = markers[6].getBoundingClientRect(), hit = t.plot("line").lastElementChild
        hit.dispatchEvent(new PointerEvent("pointermove", { clientX: box.x + box.width / 2, clientY: box.y + box.height / 2, bubbles: true, pointerId: 1 }))
      }
      const seen = []
      for (let i = 0; i < 6; i++) { seen.push([+dot.getAttribute("cx"), +cross.getAttribute("x1"), +dot.getAttribute("cy"), layer.querySelector("text").textContent]); await t.frame() }
      await t.rest("line")
      const last = markers.at(-1).getBBox()
      return { x: by === "keyboard" ? last.x + last.width / 2 : x, head: by === "keyboard" ? "11" : "6", seen, end: [+dot.getAttribute("cx"), +dot.getAttribute("cy")] }
    }, by)
    for (const [cx, x1, cy, head] of r.seen) {
      assert.ok(Math.abs(cx - r.x) < 0.6 && Math.abs(x1 - r.x) < 0.6 && head === r.head, by + ": the dot is on another point than the tooltip: " + JSON.stringify(r))
      assert.ok(Math.abs(cy - r.end[1]) < 0.6, by + ": the dot is not where the tooltip is: " + JSON.stringify(r))
    }
    await close(page)
  }

  // Series that change places move, without drawing themselves in again; so does one
  // that the legend took away and brought back.
  {
    const page = await open("points=12&only=line,area,range")
    for (const id of ["line", "area", "range"]) {
      const r = await page.evaluate(async id => {
        const lines = () => [...t.plot(id).querySelectorAll("g[data-s]")], before = lines()
        drawn.length = 0
        let clipped = 0
        for (let n = 0; n < 2; n++) {
          t.click("reverse")
          for (let i = 0; i < 4; i++) { await t.frame(); clipped += lines().filter(g => getComputedStyle(g).clipPath !== "none").length }
          await t.rest(id)
          if (n === 0 && (lines()[0] !== before[1] || lines()[1] !== before[0])) return "the series were made again or did not change places"
        }
        for (let n = 0; n < 2; n++) { document.querySelector("#" + id + "-legend-1").click(); await t.frame(); await t.rest(id) }
        t.click("hide"); await t.frame(); await t.frame(); t.click("hide"); await t.frame(); await t.frame()
        return lines().length === 2 && !clipped && !drawn.length ? "" : JSON.stringify({ lines: lines().length, clipped, drawn })
      }, id)
      assert.equal(r, "", id + ": " + r)
    }
    await close(page)
  }

  // The entrance draws a line along the time: from the left, or from the right.
  for (const locale of ["en", "ar"]) {
    const page = await open("points=12&only=line,area,spark,range,bar&locale=" + locale)
    for (const id of ["line", "area", "spark", "range"]) {
      const r = await page.evaluate(id => {
        const sides = drawn.filter(d => d[0] === id).map(d => d[1])
        return { sides, series: t.plot(id).querySelectorAll("g[data-s]").length, left: t.plot(id).querySelectorAll("g[data-enter]").length }
      }, id)
      assert.deepEqual(r.sides, Array(r.series).fill(locale === "ar" ? "rtl" : "ltr"), id)
      assert.equal(r.left, 0, id + ": the entrance can play again")
    }
    assert.ok(await page.evaluate(() => !drawn.some(d => d[0] === "bar")), "bars draw themselves in like a line")
    // In an Arabic page the first point stays on the right while the data changes.
    await page.evaluate(() => t.amount(60))
    await likeNew(page, "line", "a change in " + locale)
    await close(page)
  }

  // No entrance plays under reduced motion, and none is left for later, as when the
  // preference changes.
  {
    const page = await open("points=12&only=line,area,spark,range", { reducedMotion: "reduce" })
    await page.emulateMedia({ reducedMotion: "no-preference" })
    await page.evaluate(async () => { t.amount(60); await t.rest("line") })
    assert.deepEqual(await page.evaluate(() => drawn), [], "lines draw themselves in under reduced motion")
    await close(page)
  }
  // An entrance that is over before the chart can hear of it, as on a page from the
  // server, or that never runs, does not stay behind.
  {
    const page = await open("points=12&only=line,range", { still: true })
    assert.deepEqual(await page.evaluate(() => drawn), [])
    await close(page)
  }
  // A chart that is mounted out of sight has its entrance when it is first shown.
  {
    const page = await open("points=12&only=line&hidden=1")
    await page.evaluate(async () => { for (let i = 0; i < 5; i++) await t.frame(); t.click("hide") })
    await page.waitForFunction(() => drawn.length === 2)
    await settled(page)
    await page.evaluate(async () => { t.click("hide"); await t.frame(); await t.frame(); t.click("hide"); await t.frame(); await t.frame() })
    assert.equal(await page.evaluate(() => drawn.length), 2, "a chart that is shown again draws itself in again")
    await close(page)
  }

  if (process.env.SHOTS) {
    for (const [name, query, width] of [["light", "", 1000], ["dark", "&mode=dark", 1000], ["contrast", "&mode=contrast", 1000], ["narrow", "", 360], ["arabic", "&locale=ar", 1000]]) {
      const page = await open("points=12" + query, { viewport: { width, height: 900 } })
      await page.evaluate(async () => { t.amount(70); for (let i = 0; i < 5; i++) await t.frame() })
      for (const id of names) await page.evaluate(id => t.rest(id), id)
      await settled(page)
      for (const id of [...names, "share"]) await page.locator("#wrap-" + id).screenshot({ path: join(process.env.SHOTS, "chartmotion-" + name + "-" + id + ".png") })
      await close(page)
    }
  }
  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("chartmotion: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
