// Checks in Chromium that widgets make room: no word breaks and nothing leaves the window
// with letters of twice the size on a phone, a finger finds every small button, a focus
// ring is not cut off, a sticky bar covers nothing that has the focus, and paper shows
// all of a MatrixTable.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-room-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./room"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en" dir="ltr"><meta name="viewport" content="width=device-width"><title>Room</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

async function check(name, run) {
  try {
    await run()
  } catch (e) {
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}

// brokenWords lists the words under a selector whose letters are on more than one line. A
// line may end after a hyphen, as in a date.
const brokenWords = (page, selector) => page.locator(selector).first().evaluate(root => {
  const out = []
  const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
  while (walk.nextNode()) {
    const node = walk.currentNode
    for (const m of node.data.matchAll(/[^\s-]+/g)) {
      const r = document.createRange()
      r.setStart(node, m.index)
      r.setEnd(node, m.index + m[0].length)
      const tops = new Set([...r.getClientRects()].filter(b => b.width > 0).map(b => Math.round(b.top)))
      if (tops.size > 1) out.push(m[0])
    }
  }
  return out
})
const box = (page, selector) => page.locator(selector).first().evaluate(el => {
  const r = el.getBoundingClientRect()
  return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width, height: r.height }
})
// widen gives the page a font with wide letters, so that the room does not depend on the
// fonts of the computer.
const widen = page => page.addStyleTag({ content: '* { font-family: Verdana, "DejaVu Sans", sans-serif !important }' })
const beside = (a, b) => a.top < b.bottom && b.top < a.bottom

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const open = async (path, { width = 360, height = 800, large = false, touch = false, rtl = false, ready = "h1" } = {}) => {
    const context = await browser.newContext({ viewport: { width, height }, hasTouch: touch, isMobile: touch, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + path)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator(ready).first().waitFor()
    await page.evaluate(([large, rtl]) => {
      if (large) document.documentElement.style.fontSize = "200%"
      if (rtl) document.documentElement.dir = "rtl"
    }, [large, rtl])
    await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
    if (process.env.SHOTS) await page.screenshot({ fullPage: true, path: join(process.env.SHOTS, `room-${path.replaceAll("/", "") || "widgets"}-${width}${large ? "-large" : ""}${touch ? "-touch" : ""}${rtl ? "-rtl" : ""}.png`) })
    return page
  }
  const fits = async (page, what) => assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), what + " fits the window")

  for (const rtl of [false, true]) {
    await check(`letters of twice the size break no word, rtl ${rtl}`, async () => {
      const page = await open("/", { large: true, rtl })
      await fits(page, "the page")
      const whole = async font => {
        for (const id of ["panel", "folding", "accordion", "alert", "alert-end", "alert-wide", "facts", "empty", "rules", "board"]) assert.deepEqual(await brokenWords(page, "#" + id), [], id + font)
      }
      await whole("")
      const title = await box(page, "#panel h3 span span"), action = await box(page, "#panel button")
      assert.ok(action.top >= title.bottom, "the action is below the title")
      const icon = await box(page, "#alert > span"), words = await box(page, "#alert > div"), button = await box(page, '#alert button:has-text("Update")')
      assert.ok(words.top >= icon.bottom && button.top >= words.bottom, "the icon, the words and the button are below each other")
      // Closed points along the text and open points down, as in kit.Disclosure.
      const turn = selector => page.locator(selector).evaluate(el => { const m = new DOMMatrix(getComputedStyle(el).transform); return Math.round(Math.atan2(m.b, m.a) * 180 / Math.PI) })
      assert.equal(await turn('#folding [data-up="true"]'), 0)
      assert.equal(await turn('#accordion button >> nth=0 >> [data-up="false"]'), rtl ? 90 : -90)
      await widen(page)
      await whole(" with wide letters")
      await fits(page, "the page with wide letters")
      await page.context().close()
    })

    await check(`the days of a month stay whole, rtl ${rtl}`, async () => {
      const page = await open("/dates", { large: true, rtl })
      await fits(page, "the page")
      for (const id of ["plain", "range", "fluid"]) {
        assert.deepEqual(await brokenWords(page, "#" + id), [], id)
        const month = await box(page, `#${id}-month`), prev = await box(page, `#${id} button`)
        assert.ok(prev.top >= month.bottom - 1, id + ": the month is above the buttons")
        assert.ok(await page.locator(`#${id} table`).evaluate(el => el.parentElement.scrollWidth > el.parentElement.clientWidth), id + ": the days scroll in their own box")
      }
      await widen(page)
      for (const id of ["plain", "range", "fluid"]) assert.deepEqual(await brokenWords(page, "#" + id), [], id + " with wide letters")
      await page.context().close()
    })
  }

  await check("a wide calendar has room for an amount, a narrow one is compact", async () => {
    let page = await open("/dates", { width: 1280 })
    const cell = '#fluid td:has-text("$1,234") >> nth=1'
    let at = await page.locator(cell).evaluate(el => {
      const r = el.getBoundingClientRect(), n = el.querySelector("span").getBoundingClientRect(), c = el.querySelector("div").getBoundingClientRect()
      return { width: r.width, height: r.height, corner: n.left - r.left < 20 && n.top - r.top < 20, below: c.top >= n.bottom - 2, inside: c.right <= r.right }
    })
    assert.ok(at.width > 100 && at.height >= 72 && at.corner && at.below && at.inside, JSON.stringify(at))
    assert.equal((await box(page, "#fluid")).width, 960)
    assert.equal((await box(page, "#plain")).width, 280, "a calendar without Fluid keeps its width")
    assert.ok(beside(await box(page, "#plain-month"), await box(page, "#plain button")), "the month is between the buttons")
    await page.context().close()
    page = await open("/dates")
    await fits(page, "the page")
    at = await page.locator("#fluid").evaluate(el => ({ over: [...el.querySelectorAll("td div")].filter(d => d.firstElementChild && d.firstElementChild.getBoundingClientRect().width > d.closest("td").getBoundingClientRect().width).length, scrolls: el.querySelector("table").parentElement.scrollWidth > el.querySelector("table").parentElement.clientWidth }))
    assert.deepEqual(at, { over: 0, scrolls: false })
    await page.context().close()
  })

  await check("rows of one list have one shape, whatever their text", async () => {
    for (const width of [290, 360, 1280]) {
      const page = await open("/", { width })
      for (const rows of ["#rules li:has(button)", '#board li:has([data-card])']) {
        const shapes = await page.locator(rows).evaluateAll(els => els.map(el => {
          const handle = el.querySelector("button").getBoundingClientRect(), text = el.lastElementChild.getBoundingClientRect()
          return text.top < handle.bottom && text.left > handle.left
        }))
        assert.equal(new Set(shapes).size, 1, `${rows} at ${width}: ${shapes}`)
      }
      await page.context().close()
    }
  })

  await check("a board card's content fills it, and a long lane shows the first cards", async () => {
    const page = await open("/", { width: 1280 })
    const cards = page.locator("#board [data-card]")
    assert.equal(await cards.count(), 3)
    const at = await cards.first().evaluate(el => ({ content: el.getBoundingClientRect().right, card: el.closest("li").getBoundingClientRect().right }))
    assert.ok(at.card - at.content < 20, JSON.stringify(at))
    assert.equal(await page.locator('#board button[aria-haspopup]').count(), 0, "HideMenu leaves the menus out")
    await page.locator("#board-high-more").focus()
    await page.keyboard.press("Enter")
    assert.equal(await cards.count(), 7)
    assert.equal(await page.evaluate(() => document.activeElement.id), "board-high-more")
    await page.context().close()
  })

  await check("buttons that wrap stand under the text", async () => {
    const page = await open("/")
    const at = await box(page, "#empty")
    const lines = await page.locator("#empty").evaluate(el => {
      const lines = {}
      for (const b of el.querySelectorAll("button")) {
        const r = b.getBoundingClientRect(), line = lines[Math.round(r.top)] ||= { left: r.left, right: r.right }
        line.left = Math.min(line.left, r.left)
        line.right = Math.max(line.right, r.right)
      }
      return Object.values(lines)
    })
    assert.ok(lines.length > 1, "the buttons wrap")
    for (const line of lines) assert.ok(Math.abs(line.left + line.right - at.left - at.right) <= 2, "every line is centred: " + JSON.stringify(lines))
    const start = await box(page, "#empty-start h3")
    assert.equal((await box(page, '#empty-start button:has-text("Add")')).left, start.left)
    await page.context().close()
  })

  await check("a toast sets its action beside the words when both fit, and breaks no word", async () => {
    for (const [large, side] of [[false, true], [true, false]]) {
      const page = await open("/", { large })
      await page.locator("#say").click()
      await page.locator("#saved").waitFor()
      assert.deepEqual(await brokenWords(page, "#saved"), [])
      assert.equal(beside(await box(page, "#saved strong"), await box(page, '#saved button:has-text("Undo")')), side, "large " + large)
      if (!large) {
        await page.locator("#say-long").click()
        await page.locator("#long").waitFor()
        assert.ok(beside(await box(page, "#long span:has-text('All of')"), await box(page, '#long button:has-text("Undo")')), "beside a wrapping sentence at normal size")
      }
      if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `room-toast${large ? "-large" : ""}.png`) })
      await page.context().close()
    }
  })

  await check("the time of a toast stands still under the pointer and the focus", async () => {
    const page = await open("/", { width: 1280 })
    const saved = page.locator("#saved")
    await page.locator("#say").click()
    await saved.hover()
    await page.waitForTimeout(2200)
    assert.ok(await saved.isVisible(), "held by the pointer")
    await page.mouse.move(5, 5)
    await saved.waitFor({ state: "detached" })
    await page.locator("#say").click()
    await saved.locator('button:has-text("Undo")').focus()
    await page.waitForTimeout(2200)
    assert.ok(await saved.isVisible(), "held by the focus")
    await page.locator("#say").focus()
    await saved.waitFor({ state: "detached" })
    await page.context().close()
  })

  await check("an entry of a nested menu closes every menu and gives the focus back", async () => {
    const page = await open("/", { width: 1280 })
    const item = name => page.locator(`[role="menuitem"]:has-text("${name}")`)
    const closed = async (what, focus) => {
      await page.waitForFunction(() => !document.querySelector('[role="menu"]'))
      assert.equal(await page.locator("#chosen").textContent(), what)
      assert.ok(await page.evaluate(focus => !!document.activeElement.closest(focus), focus), "the focus is back on " + focus)
    }
    await page.locator("#menu button").click()
    await item("Download").click()
    await item("PDF").click()
    await closed("pdf", "#menu button")
    // An entry that opens under the pointer takes the focus, also between two keys.
    await page.mouse.move(1270, 790)
    await page.locator("#menu button").press("ArrowDown")
    await page.keyboard.press("ArrowDown")
    await page.keyboard.press("ArrowRight")
    await item("PDF").waitFor()
    await page.keyboard.press("ArrowDown")
    await page.keyboard.press("ArrowRight")
    await item("CSV").waitFor()
    await page.keyboard.press("Enter")
    await closed("csv", "#menu button")
    await page.locator("#area").click({ button: "right" })
    await item("Download").click()
    await item("PDF").click()
    await closed("pdf", "#area")
    await page.locator('#menubar button').click()
    await item("Download").click()
    await item("Table").click()
    await item("CSV").click()
    await closed("csv", "#menubar button")
    await page.context().close()
  })

  await check("a tall dialog scrolls inside the window", async () => {
    const page = await open("/", { width: 800, height: 600 })
    await page.locator("#open-tall").click()
    const dialog = page.locator('[role="dialog"]')
    await dialog.waitFor()
    const at = await box(page, '[role="dialog"]')
    assert.ok(at.top >= 0 && at.bottom <= 600, JSON.stringify(at))
    const ok = await box(page, '[role="dialog"] button:has-text("Agree")')
    assert.ok(ok.bottom <= 600, "the action is in the window")
    assert.ok(await dialog.evaluate(el => [...el.querySelectorAll("*")].some(e => e.scrollHeight > e.clientHeight + 1000 && getComputedStyle(e).overflowY === "auto")), "the body scrolls")
    await page.context().close()
  })

  await check("the body of a drawer has room for a focus ring", async () => {
    const page = await open("/")
    await page.locator("#open-form").click()
    const radio = page.locator('[role="dialog"] input[type="radio"]').first()
    await radio.focus()
    const at = await radio.evaluate(el => {
      let p = el.parentElement
      while (getComputedStyle(p).overflowY !== "auto") p = p.parentElement
      const s = getComputedStyle(el)
      return { room: el.getBoundingClientRect().left - p.getBoundingClientRect().left, ring: parseFloat(s.outlineWidth) + parseFloat(s.outlineOffset), sideways: p.scrollWidth > p.clientWidth }
    })
    assert.ok(at.room >= at.ring && !at.sideways, JSON.stringify(at))
    await page.context().close()
  })

  await check("a finger finds every small button", async () => {
    const page = await open("/kit", { touch: true })
    // reach is the width and the height in which a press hits an element.
    const reach = selector => page.locator(selector).first().evaluate(el => {
      el.scrollIntoView({ block: "center" })
      const r = el.getBoundingClientRect(), x = (r.left + r.right) / 2, y = (r.top + r.bottom) / 2
      const far = (dx, dy) => {
        let n = 0
        for (let at; n < 60 && (at = document.elementFromPoint(x + dx * (n + 0.5), y + dy * (n + 0.5))) && el.contains(at); n++);
        return n
      }
      return [far(-1, 0) + far(1, 0), far(0, -1) + far(0, 1)]
    })
    for (const selector of ["#icon", "#chip-remove", "#combo ~ button, div:has(> #combo) button", 'button[aria-label="Clear"], div:has(> #search) button', "#quiet summary, summary"]) {
      const at = await reach(selector)
      assert.ok(at[0] >= 44 && at[1] >= 44, selector + " " + at)
    }
    await page.context().close()
    const bar = await open("/bar", { touch: true })
    assert.ok((await box(bar, "#nav a")).height >= 44, "the brand link")
    await bar.context().close()
  })

  await check("the kit: a named colour text that follows, a joined strip, no gap for a missing label", async () => {
    const page = await open("/kit")
    const hex = page.locator("#colour-hex")
    assert.equal(await page.getByRole("textbox", { name: /Accent/ }).and(hex).count(), 1)
    await page.locator("#green").click()
    assert.equal(await hex.inputValue(), "#00aa00")
    await hex.fill("#00a")
    await hex.press("End")
    assert.equal(await hex.inputValue(), "#00a", "what is typed stays as it is typed")
    await fits(page, "the page")
    for (const id of ["joined", "toggles"]) {
      const at = await page.locator("#" + id).evaluate(el => {
        const strip = el.matches('[role="group"]') ? el : el.querySelector('[role="group"]')
        const frame = strip.getBoundingClientRect(), rows = new Map()
        for (const b of strip.querySelectorAll("button")) {
          const r = b.getBoundingClientRect(), row = rows.get(Math.round(r.top)) || { left: r.left, right: r.right }
          rows.set(Math.round(r.top), { left: Math.min(row.left, r.left), right: Math.max(row.right, r.right) })
        }
        return { rows: rows.size, filled: [...rows.values()].every(r => r.left - frame.left <= 2 && frame.right - r.right <= 2), inside: strip.scrollWidth <= strip.clientWidth }
      })
      assert.ok(at.rows > 1 && at.filled && at.inside, id + ": " + JSON.stringify(at))
    }
    assert.ok(Math.abs((await box(page, "#bare")).top - (await box(page, "#add")).top) < 1, "the field and the button are level")
    await page.context().close()
  })

  await check("a sticky bar covers nothing that takes the focus", async () => {
    for (const o of [{ width: 1280, height: 900 }, { width: 360 }, { width: 1280, height: 900, large: true }]) {
      const page = await open("/bar", { ...o, ready: "#tabs" })
      const what = JSON.stringify(o)
      for (let i = 0; i < 12 && await page.evaluate(() => document.activeElement.id !== "find"); i++) {
        await page.keyboard.press("Tab")
        const at = await page.evaluate(() => ({ id: document.activeElement.id, top: document.activeElement.getBoundingClientRect().top, inBar: !!document.activeElement.closest("#nav"), bar: document.querySelector("#nav").getBoundingClientRect().bottom }))
        assert.ok(at.inBar || at.top >= at.bar, what + " " + JSON.stringify(at))
      }
      assert.equal(await page.evaluate(() => document.activeElement.id), "find", what)
      const room = await page.evaluate(() => [parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop), document.querySelector("#nav").offsetHeight])
      assert.ok(room[0] >= room[1], what + " " + room)
      await page.evaluate(() => { location.hash = "/dates" })
      await page.locator("#plain").waitFor()
      assert.equal(await page.evaluate(() => getComputedStyle(document.documentElement).scrollPaddingTop), "auto", "the room goes with the bar")
      await page.context().close()
    }
  })

  await check("paper shows every period and every row", async () => {
    const page = await open("/paper", { width: 740, height: 1000 })
    const shown = selector => page.locator(selector).evaluateAll(els => els.filter(el => el.getClientRects().length > 0).length)
    assert.equal(await shown('#whole [role="columnheader"]'), 2, "a narrow screen shows one period")
    await page.emulateMedia({ media: "print" })
    if (process.env.SHOTS) await page.screenshot({ fullPage: true, path: join(process.env.SHOTS, "room-paper.png") })
    assert.equal(await shown('#whole [role="columnheader"]'), 14)
    assert.equal(await shown('#whole [role="gridcell"]'), 30 * 13)
    assert.equal(await shown('[data-matrix-controls] button'), 0)
    const at = await page.locator("#whole").evaluate(el => ({ cut: el.scrollHeight > el.clientHeight + 1, over: el.scrollWidth > el.clientWidth + 1, sticky: [...el.querySelectorAll("*")].some(e => getComputedStyle(e).position === "sticky") }))
    assert.deepEqual(at, { cut: false, over: false, sticky: false })
    assert.equal(await shown("#pieces"), 0)
    assert.equal(await shown("[data-matrix-print] table"), 2)
    assert.deepEqual(await page.locator("[data-matrix-print] table").evaluateAll(ts => ts.map(t => [t.tHead.rows[0].cells.length, t.tBodies[0].rows.length])), [[7, 30], [8, 30]])
    await fits(page, "the sheet")
    await page.context().close()
  })

  await check("a chart leaves room for its labels as they are drawn", async () => {
    for (const o of [{}, { large: true }, { width: 1280 }]) {
      const page = await open("/charts", o)
      for (const id of ["money", "share"]) {
        const at = await page.locator("#" + id).evaluate(el => {
          const svg = [...el.querySelectorAll("svg")].sort((a, b) => b.clientWidth - a.clientWidth)[0], frame = svg.getBoundingClientRect()
          const texts = [...svg.querySelectorAll("text")].filter(t => t.textContent.trim()).map(t => ({ text: t.textContent, r: t.getBoundingClientRect() }))
          const cut = texts.filter(t => t.r.left < frame.left - 1 || t.r.right > frame.right + 1).map(t => t.text)
          const over = []
          for (let i = 1; i < texts.length; i++) for (let j = 0; j < i; j++) {
            const a = texts[i].r, b = texts[j].r
            if (a.left < b.right - 1 && b.left < a.right - 1 && a.top < b.bottom - 4 && b.top < a.bottom - 4) over.push(texts[i].text + " on " + texts[j].text)
          }
          return { cut, over, count: texts.length }
        })
        assert.ok(at.count > 3 && at.cut.length === 0 && at.over.length === 0, id + JSON.stringify(o) + JSON.stringify(at))
      }
      const entry = page.locator('#money button[aria-pressed]').first()
      assert.equal(await entry.evaluate(el => getComputedStyle(el).backgroundColor), "rgba(0, 0, 0, 0)", "a legend entry has no fill")
      await entry.click()
      assert.equal(await entry.getAttribute("aria-pressed"), "false")
      assert.ok(await entry.evaluate(el => [el, ...el.querySelectorAll("*")].some(e => getComputedStyle(e).textDecorationLine === "line-through")), "a hidden series is struck through")
      await page.context().close()
    }
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("room: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
