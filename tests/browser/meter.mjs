// Checks the target tick of a Meter in Chromium: it sits at the target's share of the
// bar from the start edge in both reading directions, it is hidden from assistive
// technology, its words are the meter's description, a meter without a target draws
// no tick, and the tick keeps a border in forced colours. A meter without ranges ends
// at its bar, and one with ranges keeps the element that names them as the value moves.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-meter-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./meter"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Meter</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const context = await browser.newContext({ viewport: { width: 800, height: 600 } })
  const page = await context.newPage()
  page.on("console", m => { if (m.type() === "error" || m.type() === "warning") errors.push(m.text()) })
  page.on("pageerror", e => errors.push(String(e)))
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__ === true, undefined, { timeout: 30000 })

  // The tick's centre, as a share of the bar from its start edge.
  const share = id => page.evaluate(id => {
    const meter = document.getElementById(id)
    const tick = meter.parentElement.querySelector('[aria-hidden="true"]')
    const bar = meter.getBoundingClientRect(), mark = tick.getBoundingClientRect()
    const centre = mark.left + mark.width / 2
    const rtl = getComputedStyle(meter).direction === "rtl"
    return rtl ? (bar.right - centre) / bar.width : (centre - bar.left) / bar.width
  }, id)
  for (const id of ["ltr", "rtl"]) {
    const got = await share(id)
    assert.ok(Math.abs(got - 0.25) < 0.01, `${id}: tick at ${got}, want 0.25 of the bar from the start edge`)
  }

  const described = await page.evaluate(() => {
    const meter = document.getElementById("ltr")
    const text = document.getElementById(meter.getAttribute("aria-describedby"))
    return { text: text && text.textContent, tickHidden: meter.parentElement.querySelector('[aria-hidden="true"]') !== null }
  })
  assert.equal(described.text, "Day 8 of 30", "the target text is the meter's description")
  assert.equal(described.tickHidden, true)

  const plain = await page.evaluate(() => document.getElementById("plain").parentElement.querySelectorAll('[aria-hidden="true"]').length)
  assert.equal(plain, 0, "a meter without Target draws no tick")

  // What a meter shows under its bar, and how much room it takes past the bar.
  const under = id => page.evaluate(id => {
    const meter = document.getElementById(id), field = meter.parentElement
    const after = [...field.children].slice([...field.children].indexOf(meter) + 1)
    window.lines ||= {}
    window.lines[id] ||= after[0]
    return {
      lines: after.map(e => e.textContent), same: window.lines[id] === after[0], height: field.getBoundingClientRect().height,
      room: field.getBoundingClientRect().bottom - meter.getBoundingClientRect().bottom,
      value: meter.value, spoken: meter.getAttribute("aria-valuetext"), described: meter.getAttribute("aria-describedby"),
    }
  }, id)
  const ranges = {
    bare: [[], []], "bare-rtl": [[], []], optimum: [[], []], mid: [["Of $9,300"], ["Of $9,300"]],
    low: [["Outside preferred range"], ["Good range"]], both: [["Low range"], ["High range"]],
  }
  const before = {}
  for (const step of [0, 1]) {
    for (const [id, want] of Object.entries(ranges)) {
      const got = await under(id)
      const at = `${id} at ${got.value}`
      assert.equal(got.value, step * 100, `${id}: value`)
      assert.equal(got.spoken, String(step * 100), `${at}: aria-valuetext is the reading`)
      assert.equal(got.described, null, `${at}: nothing describes it`)
      assert.deepEqual(got.lines, want[step], `${at}: lines under the bar`)
      if (want[step].length === 0) assert.ok(Math.abs(got.room) < 0.5, `${at}: ${got.room}px left under the bar, want none`)
      else assert.ok(got.room > 10, `${at}: the range has a line of its own`)
      assert.ok(got.same, `${at}: the line is the same element`)
      if (step === 0) before[id] = got.height
      else assert.equal(got.height, before[id], `${at}: the height does not follow the value`)
    }
    if (step === 0) {
      await page.click("#fill")
      await page.waitForFunction(() => document.getElementById("bare").value === 100)
    }
  }

  await page.emulateMedia({ forcedColors: "active" })
  const border = await page.evaluate(() => {
    const tick = document.getElementById("ltr").parentElement.querySelector('[aria-hidden="true"]')
    return parseFloat(getComputedStyle(tick).borderInlineStartWidth)
  })
  assert.ok(border > 0, "the tick keeps a border in forced colours")
  assert.deepEqual(errors, [], "console errors or warnings")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
console.log("meter ok")
