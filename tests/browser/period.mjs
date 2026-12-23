// Checks PeriodPicker's inline layout in Chromium at 320 px: the previous and next steps
// and the period sit on one row, a long period wraps instead of cutting off, the
// page does not scroll sideways, and a step speaks the new period once.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-period-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./period"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Periods</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const context = await browser.newContext({ viewport: { width: 320, height: 640 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)

  // The line of one picker: previous, the period and next, each measured by its box. The
  // live region is visually hidden and is not one of the three.
  const row = id => page.evaluate(id => {
    const line = document.getElementById(id).querySelector('[aria-live="polite"]').parentElement
    const boxes = [...line.children].filter(el => !el.matches('[aria-live]')).map(el => {
      const r = el.getBoundingClientRect()
      return { top: Math.round(r.top), bottom: Math.round(r.bottom), height: Math.round(r.height), left: Math.round(r.left), right: Math.round(r.right) }
    })
    return { boxes }
  }, id)

  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), true, "the page scrolls sideways at 320 px")

  for (const id of ["inline", "long"]) {
    const { boxes } = await row(id)
    assert.equal(boxes.length, 3, id + ": previous, period and next are not the three children of one line")
    const [prev, period, next] = boxes
    assert.ok(period.top <= prev.bottom && prev.top <= period.bottom, id + ": the period does not sit on the same row as previous")
    assert.ok(period.top <= next.bottom && next.top <= period.bottom, id + ": next does not sit on the same row as the period")
    assert.ok(period.right <= next.left + 1 && prev.right <= period.left + 1, id + ": the three parts overlap or run past their neighbours")
  }
  const longStyle = await page.evaluate(() => getComputedStyle(document.querySelector("#long button[aria-haspopup], #long span")).whiteSpace)
  assert.notEqual(longStyle, "nowrap", "long period should wrap instead of cutting off")

  const live = () => page.evaluate(() => document.querySelector('#inline [aria-live="polite"]').textContent.trim())
  assert.equal(await page.locator('[aria-live="polite"]').count(), 2, "one live region per picker is expected")
  const before = await live()
  assert.match(before, /^[A-Za-z]+ 2026$/, "the period in words before the step: " + before)
  await page.getByRole("button", { name: "Next month" }).first().click()
  await page.waitForFunction(old => document.querySelector('#inline [aria-live="polite"]').textContent.trim() !== old, before)
  assert.notEqual(await live(), before, "a step did not change the spoken period")

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("period: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
