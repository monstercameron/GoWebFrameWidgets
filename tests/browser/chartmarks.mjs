// Checks marks, shaded thresholds, fading fills and one filled line beside a plain
// one in Chromium at 1280 and 320 px, under a strict CSP with a nonce:
// marks stand on their points, labels stay in the plot and apart, the shaded side
// ends at the axis, gradients belong to one chart, and every mark is also told in
// words. The page does it all in the stock font, in one as wide as DejaVu Sans and in a
// condensed one, all served by the suite, so the fonts of the machine do not matter. With SHOTS=<dir> it also writes a screenshot of each chart.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-chartmarks-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./chartmarks"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
// The charts ask for Barlow first, so each font goes by that name. The wide one is
// Barlow stretched to the width of the bold DejaVu Sans, at its usual height.
const fonts = {
  stock: { file: "barlow-latin-", rules: "" },
  wide: { file: "barlow-latin-", rules: "size-adjust: 135%; ascent-override: 74%; descent-override: 18%; line-gap-override: 0%;" },
  narrow: { file: "barlow-condensed-latin-", rules: "" },
}
const page0 = font => '<!doctype html><html lang="en"><link rel="stylesheet" href="/' + font + '.css"><meta name="viewport" content="width=device-width"><title>Chart marks</title><div id="app"></div><script src="/exec.js" nonce="n1"></script><script src="/boot.js" nonce="n1"></script>'
const boot = 'const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec], "/boot.js": ["text/javascript", boot] }
for (const weight of [500, 600]) for (const name of ["barlow-latin-", "barlow-condensed-latin-"]) {
  const file = name + weight + "-normal.woff2"
  files["/" + file] = ["font/woff2", await readFile(new URL("../../public/fonts/" + file, import.meta.url))]
}
for (const [name, { file, rules }] of Object.entries(fonts)) {
  files["/" + name + ".css"] = ["text/css", [500, 600].map(weight => `@font-face { font-family: "Barlow"; font-weight: ${weight}; src: url("/${file}${weight}-normal.woff2") format("woff2"); ${rules} }`).join("\n")]
}
const server = createServer((req, res) => {
  const url = new URL(req.url, "http://127.0.0.1")
  const [type, body] = files[url.pathname] || ["text/html", page0(url.searchParams.get("font"))]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'nonce-n1'; img-src 'self' data:" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

// What a chart draws, in the svg's own coordinates.
const read = (page, id) => page.evaluate(id => {
  const svg = document.querySelector("#" + id + "-plot svg")
  const box = e => { const b = e.getBBox(); return { x: b.x, y: b.y, w: b.width, h: b.height, text: e.textContent } }
  const lines = [...svg.querySelectorAll("line")].filter(l => l.getAttribute("x1") !== l.getAttribute("x2"))
  const band = svg.querySelector("rect[data-tone]"), ref = svg.querySelector("line[data-tone]")
  const fade = [...svg.querySelectorAll("path[data-fade]")]
  return {
    width: svg.viewBox.baseVal.width, height: svg.viewBox.baseVal.height,
    left: Math.min(...lines.map(l => +l.getAttribute("x1"))), bottom: Math.max(...lines.map(l => +l.getAttribute("y1"))),
    marks: [...svg.querySelectorAll("[data-mark]")].map(g => {
      const m = g.transform.baseVal.consolidate().matrix, s = getComputedStyle(g.firstElementChild)
      return { index: g.dataset.mark, tone: g.dataset.tone || "", x: m.e, y: m.f, fill: s.fill, d: g.firstElementChild.getAttribute("d"), own: g.firstElementChild.classList.contains("drop"), box: box(g) }
    }),
    labels: [...svg.querySelectorAll("[data-mark-label]")].map(box),
    refs: ref ? [...svg.querySelectorAll("text")].filter(t => /Amount to keep|المبلغ المحفوظ/.test(t.textContent)).map(box) : [],
    band: band && { ...box(band), fill: getComputedStyle(band).fill }, ref: ref && { y: +ref.getAttribute("y1"), stroke: getComputedStyle(ref).stroke },
    fades: fade.map(p => ({ fill: getComputedStyle(p).fill, stops: [...p.parentNode.querySelectorAll("stop")].map(s => [getComputedStyle(s).stopColor, +getComputedStyle(s).stopOpacity]) })),
    line: getComputedStyle([...svg.querySelectorAll("g[data-s] path")].find(p => getComputedStyle(p).fill === "none")).stroke,
  }
}, id)

const inside = (l, c, name) => assert.ok(l.x >= 0 && l.x + l.w <= c.width && l.y >= 0 && l.y + l.h <= c.bottom + 1, name + ": " + l.text + " leaves the plot " + JSON.stringify(l))
const apart = (list, name) => {
  for (const [i, a] of list.entries()) for (const b of list.slice(i + 1)) {
    assert.ok(a.x + a.w <= b.x || b.x + b.w <= a.x || a.y + a.h <= b.y + 1 || b.y + b.h <= a.y + 1, name + ": " + a.text + " overlaps " + b.text)
  }
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const wide = {}
  for (const font of Object.keys(fonts)) for (const width of [1280, 320]) {
    const context = await browser.newContext({ viewport: { width, height: 900 } })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:|Content Security Policy/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/?font=" + font)
    await page.waitForFunction(() => window.__FW_WASM_READY__, null, { timeout: 30000 })
    await page.locator("#stack-plot svg").first().waitFor()
    await page.evaluate(() => Promise.all([500, 600].map(weight => document.fonts.load(weight + " 12px Barlow"))))
    wide[font] = await page.evaluate(() => {
      const c = document.createElement("canvas").getContext("2d")
      c.font = "600 12px Barlow"
      return c.measureText("Mark number 1").width
    })
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), width + "px: the page scrolls sideways")
    // The chart draws again once its width is measured.
    await page.waitForFunction(() => document.querySelectorAll("#light-plot > svg").length === 1 && Math.abs(document.querySelector("#light-plot svg").viewBox.baseVal.width - document.querySelector("#light-plot").clientWidth) < 2)

    for (const id of ["light", "dark", "contrast", "arabic"]) {
      const name = id + " in " + font + " at " + width, c = await read(page, id)
      // Five drops and the lowest point, each on its day.
      assert.equal(c.marks.length, 6, name + ": marks")
      assert.equal(c.marks.filter(m => m.own).length, 5, name + ": drops")
      const drops = c.marks.filter(m => m.own), low = c.marks.find(m => !m.own)
      assert.equal(low.tone, "warning")
      for (const [i, m] of drops.slice(1).entries()) assert.ok(id === "arabic" ? m.x < drops[i].x : m.x > drops[i].x, name + ": the drops follow the days")
      assert.ok(drops.every(m => m.fill === c.line), name + ": a drawing takes the colour of its series")
      assert.notEqual(low.fill, c.line, name + ": the tone has a colour of its own")
      assert.notEqual(low.d.replace(/[\d.\s-]/g, ""), "MaaZ", name + ": the tone has a shape of its own")
      assert.ok(Math.max(...drops.map(m => m.y)) <= low.y, name + ": the lowest point is lowest")
      // Its label shows the amount.
      assert.equal(c.labels.length, 1, name + ": labels")
      assert.match(c.labels[0].text, /\$320/)
      inside(c.labels[0], c, name)
      apart([...c.labels, ...c.refs, { ...low.box, text: "the mark" }], name)
      // The shaded side goes from the threshold to the axis, under the lowest point's threshold.
      assert.ok(Math.abs(c.band.y - c.ref.y) < 0.1 && Math.abs(c.band.y + c.band.h - c.bottom) < 0.1, name + ": the shade is " + JSON.stringify(c.band) + " for " + c.ref.y + " to " + c.bottom)
      assert.ok(low.y > c.ref.y, name + ": the lowest point is in the shade")
      // One of the two lines is filled, and its fill is gone at the axis.
      assert.equal(c.fades.length, 1, name + ": fills")
      assert.equal(c.fades[0].fill, 'url("#' + id + '-fade-0")')
      assert.deepEqual(c.fades[0].stops.map(s => s[1]), [0.33, 0], name + ": the fade")
      assert.equal(c.fades[0].stops[0][0], c.line, name + ": the fade has the colour of the line")
      const words = await page.locator("#" + id + "-auto").textContent()
      assert.ok(words.includes("$320") && words.includes("$500") && words.includes(id === "arabic" ? "المبلغ المحفوظ" : "Amount to keep: shaded up to $500."), name + ": " + words)
      assert.match(await page.locator("#" + id + "-table").textContent(), /\$1280 \(Rent\)/)
    }
    assert.ok(await page.evaluate(() => new Set([...document.querySelectorAll("[id]")].map(e => e.id)).size === document.querySelectorAll("[id]").length), "ids repeat")

    const edges = await read(page, "edges")
    assert.equal(edges.marks.length, 3)
    // Both upper labels do not fit side by side on a phone; the first one stays.
    assert.deepEqual(edges.labels.map(l => /first|lowest|last/.exec(l.text)[0]), width > 320 ? ["first", "lowest", "last"] : ["first", "lowest"], width + "px: the labels at the edges")
    for (const l of edges.labels) { inside(l, edges, "edges in " + font + " at " + width); assert.ok(l.x >= edges.left - 1, l.text + " covers the axis") }
    apart(edges.labels, "edges in " + font + " at " + width)
    const crowd = await read(page, "crowd")
    assert.equal(crowd.marks.length, 9)
    assert.ok(crowd.labels.length >= 1 && (width > 320 ? crowd.labels.length >= 6 : crowd.labels.length < 9), "crowd in " + font + " at " + width + ": " + crowd.labels.length + " labels")
    for (const l of crowd.labels) inside(l, crowd, "crowd in " + font + " at " + width)
    apart(crowd.labels, "crowd in " + font + " at " + width)
    assert.equal(new Set(crowd.marks.map(m => m.d.replace(/[\d.\s-]/g, ""))).size >= 3, true, "tones differ in shape")
    const auto = await page.locator("#crowd-auto").textContent()
    assert.ok(auto.includes("Mark number 8") && !auto.includes("Mark number 9") && auto.includes("More marks are in the data table."), auto)
    assert.match(await page.locator("#crowd-table").textContent(), /\(Mark number 9\)/)

    // A stacked mark stands on the top of its band.
    const stack = await read(page, "stack")
    assert.equal(stack.fades.length, 2)
    assert.ok(stack.marks[0].y < stack.bottom / 4, "the mark is at the top of the stack")
    assert.match(await page.locator("#stack-table").textContent(), /15 \(75%\) \(Holiday\)/)

    // The tooltip of a point with two marks is cut to the widest tooltip, 16rem. Its box is
    // sized for the stock font, so only there and in a narrower one is the box the limit.
    const low = (await read(page, "light")).marks.find(m => m.tone === "warning")
    const plot = await page.locator("#light-plot").evaluate(e => { e.scrollIntoView({ block: "center" }); const b = e.getBoundingClientRect(); return { x: b.x, y: b.y } })
    await page.mouse.move(plot.x + low.x, plot.y + low.y)
    await page.waitForFunction(() => [...document.querySelectorAll("#light-plot text")].some(e => /^Balance: \$320 \(/.test(e.textContent)))
    const tip = await page.evaluate(() => {
      const text = [...document.querySelectorAll("#light-plot text")].find(e => /^Balance: /.test(e.textContent)), b = text.getBBox()
      return { text: text.textContent, end: b.x + b.width, box: +text.parentNode.querySelector("rect").getAttribute("width") }
    })
    assert.ok(tip.end <= (font === "wide" ? 256 : tip.box), font + " at " + width + ": the tooltip leaves its box " + JSON.stringify(tip))
    await page.mouse.move(0, 0)

    if (width === 1280) {
      // Hiding a series takes its marks, its fill and its fading away; showing it brings them back.
      await page.locator("#light-legend-0").focus()
      await page.keyboard.press("Enter")
      await page.waitForFunction(() => !document.querySelector("#light-plot [data-mark]") && !document.querySelector("#light-plot path[data-fade]"))
      assert.equal(await page.evaluate(() => document.activeElement.id), "light-legend-0", "the focus stays on the legend")
      await page.keyboard.press("Enter")
      await page.waitForFunction(() => document.querySelectorAll("#light-plot g[data-mark]").length === 6)
      // The keyboard announces the mark with the value.
      await page.locator("#moving-plot").focus()
      await page.keyboard.press("Home")
      await page.keyboard.press("ArrowRight")
      await page.keyboard.press("ArrowRight")
      await page.waitForFunction(() => document.querySelector("#moving [role=status]").textContent === "2, Moving: 2 (Now)")
      // A mark follows its data without moving the focus.
      const before = (await read(page, "moving")).marks[0]
      await page.evaluate(() => document.querySelector("#move").click())
      await page.waitForFunction(() => document.querySelector("#moving-plot [data-mark]").dataset.mark === "3")
      const after = (await read(page, "moving")).marks[0]
      assert.ok(after.x > before.x && after.y < before.y, "the mark moved to the new point")
      assert.equal(await page.evaluate(() => document.activeElement.id), "moving-plot")
    }
    if (process.env.SHOTS) {
      for (const id of ["light", "dark", "contrast", "arabic", "edges", "crowd", "stack"]) {
        await page.locator("#wrap-" + id).screenshot({ path: join(process.env.SHOTS, "chartmarks-" + id + "-" + font + "-" + width + ".png") })
      }
    }
    await context.close()
  }
  // DejaVu Sans needs 104 px for that text, so the wide run is as hard as it is.
  assert.ok(wide.narrow < wide.stock && wide.stock < 90 && wide.wide > 100, "the fonts did not load: " + JSON.stringify(wide))
  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("chartmarks: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
