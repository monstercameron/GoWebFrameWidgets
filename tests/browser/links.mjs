// Checks kit.Link in Chromium with a finger at 320 px and with a mouse at 320 and 1280 px:
// a Standalone link is at least the touch target under a coarse pointer and unchanged
// under a fine one, and a link in a sentence stays inline, wraps, and leaves the lines
// where they were. With SHOTS=<dir> it also writes a screenshot of each scene.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-links-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./links"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Links</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

const TARGET = 44
const alone = ["alone", "alone-inherit", "alone-sm", "alone-off", "alone-fn", "alone-new", "alone-long", "alone-short", "beside", "fact"]

// The box of an element, and the boxes of the lines of its text.
const measure = (page, selector) => page.locator(selector).first().evaluate(el => {
  const r = el.getBoundingClientRect()
  const range = document.createRange()
  range.selectNodeContents(el)
  const text = [...range.getClientRects()].filter(t => t.width > 1 && t.height > 1)
  return {
    display: getComputedStyle(el).display, boxes: el.getClientRects().length,
    left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width, height: r.height,
    textTop: Math.min(...text.map(t => t.top)), textBottom: Math.max(...text.map(t => t.bottom)),
    textLeft: Math.min(...text.map(t => t.left)), textRight: Math.max(...text.map(t => t.right)),
  }
})
const near = (a, b, by = 1.5) => Math.abs(a - b) <= by

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const { name, width, touch } of [{ name: "touch", width: 320, touch: true }, { name: "mouse", width: 320 }, { name: "wide", width: 1280 }]) {
    const context = await browser.newContext({ viewport: { width, height: 800 }, hasTouch: touch, isMobile: touch, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#ar-footer").waitFor()
    assert.equal(await page.evaluate(() => matchMedia("(pointer: coarse)").matches), !!touch, name + ": pointer")
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ": the page scrolls sideways")
    if (process.env.SHOTS) for (const lang of ["en", "ar"]) await page.locator("#" + lang).screenshot({ path: join(process.env.SHOTS, "links-" + lang + "-" + name + ".png") })

    for (const lang of ["en", "ar"]) {
      const at = id => name + " " + lang + "-" + id
      // A sentence keeps its lines, whatever the pointer.
      const inline = await measure(page, "#" + lang + "-inherit")
      assert.equal(inline.display, "inline", at("inherit"))
      if (width === 320) assert.ok(inline.boxes > 1, at("inherit") + ": wraps with the sentence")
      const [p, twin] = [await measure(page, "#" + lang + "-inherit-p"), await measure(page, "#" + lang + "-inherit-twin")]
      assert.ok(near(p.height, twin.height), at("inherit") + ": the paragraph is " + p.height + " px high, without a link " + twin.height)

      const plain = await measure(page, "#" + lang + "-plain")
      assert.equal(plain.display, "inline", at("plain"))
      for (const id of alone) {
        const m = await measure(page, "#" + lang + "-" + id)
        assert.ok(m.left >= 0 && m.right <= width, at(id) + ": inside the screen")
        if (touch) {
          assert.ok(m.height >= TARGET && m.width >= TARGET, at(id) + ": " + m.width + " by " + m.height)
          assert.ok(near(m.textTop - m.top, m.bottom - m.textBottom, 5), at(id) + ": the text is centred " + JSON.stringify(m))
          assert.ok(lang === "ar" ? near(m.textRight, m.right) : near(m.textLeft, m.left), at(id) + ": the text starts at the edge " + JSON.stringify(m))
        } else if (id !== "beside") {
          assert.equal(m.display, "inline", at(id) + ": unchanged for a mouse")
        }
      }
      if (!touch) assert.equal((await measure(page, "#" + lang + "-alone")).height, plain.height, at("alone") + ": as high as a plain link")

      // The arrow follows the last word of a label that wraps.
      const arrow = await page.locator("#" + lang + "-alone-long").evaluate(el => {
        const label = document.createRange()
        label.selectNodeContents(el.firstElementChild)
        const lines = [...label.getClientRects()], last = lines.at(-1), mark = el.querySelector("[aria-hidden]").getBoundingClientRect()
        return { lines: new Set(lines.map(l => Math.round(l.top))).size, left: last.left, right: last.right, top: last.top, bottom: last.bottom, mark: { left: mark.left, right: mark.right, top: mark.top, bottom: mark.bottom } }
      })
      if (width === 320) assert.ok(arrow.lines > 1, at("alone-long") + ": wraps")
      assert.ok(arrow.mark.top < arrow.bottom && arrow.mark.bottom > arrow.top && (lang === "ar" ? near(arrow.mark.right, arrow.left) : near(arrow.mark.left, arrow.right)), at("alone-long") + ": the arrow follows the last word " + JSON.stringify(arrow))

      if (touch) {
        const button = await measure(page, "#" + lang + "-button"), beside = await measure(page, "#" + lang + "-beside")
        assert.ok(near(button.textTop + button.textBottom, beside.textTop + beside.textBottom, 4), at("beside") + ": level with the button")
        for (const [i, link] of (await page.locator("#" + lang + "-footer a, #" + lang + "-banner a").all()).entries()) {
          const box = await link.boundingBox()
          assert.ok(box.height >= TARGET && box.width >= TARGET && box.x >= 0 && box.x + box.width <= width, at("footer") + " " + i + ": " + JSON.stringify(box))
        }
      }
    }
    if (touch) {
      // The space above the text belongs to the link.
      await page.locator("#en-alone").scrollIntoViewIfNeeded()
      const m = await measure(page, "#en-alone")
      assert.ok(m.textTop - m.top > 4, "touch: room above the text")
      await page.touchscreen.tap(m.left + 10, m.top + 2)
      await page.locator("#followed").waitFor()
    }
    await context.close()
  }
  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("links: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
