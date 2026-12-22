// Checks LegendInline on Line in Chromium at 1280 and 320 px: the labels at the line ends sit inside the
// chart and apart from each other in both reading directions, the plot keeps room for
// them, and the legend above the plot takes over where they do not fit. With
// SHOTS=<dir> it also writes a screenshot of each chart.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-endlabels-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./endlabels"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>End labels</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

// The labels of a chart: the text of its plot that carries a series name, in the
// svg's own coordinates, with the svg's size.
const labels = (page, id) => page.evaluate(id => {
  const svg = document.querySelector("#" + id + "-plot svg")
  const box = svg.viewBox.baseVal
  const out = []
  for (const t of svg.querySelectorAll("text")) {
    if (!/^(Owned|Owed|Savings|Pension|[A-E]) /.test(t.textContent)) continue
    const b = t.getBBox()
    out.push({ text: t.textContent, anchor: t.getAttribute("text-anchor"), x: b.x, y: b.y, w: b.width, h: b.height })
  }
  return { out, width: box.width, height: box.height }
}, id)
const buttons = (page, id) => page.locator("#" + id + " [role=group] button").count()

function checkLabels(name, { out, width, height }, count, rtl) {
  assert.equal(out.length, count, name + ": " + out.length + " labels")
  for (const l of out) {
    assert.ok(l.x >= 0 && l.x + l.w <= width && l.y >= 0 && l.y + l.h <= height, name + ": " + l.text + " leaves the chart " + JSON.stringify(l))
    assert.equal(l.anchor, rtl ? "end" : "start", name + ": anchor")
    assert.ok(rtl ? l.x + l.w < width / 2 : l.x > width / 2, name + ": the labels are at the " + (rtl ? "left" : "right") + " end")
  }
  for (const [i, a] of out.entries()) for (const b of out.slice(i + 1)) {
    assert.ok(a.y + a.h <= b.y || b.y + b.h <= a.y, name + ": " + a.text + " overlaps " + b.text)
  }
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const width of [1280, 320]) {
    const context = await browser.newContext({ viewport: { width, height: 900 } })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#many-plot svg").first().waitFor()
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), width + "px: the page scrolls sideways")
    if (width === 1280) {
      checkLabels("light", await labels(page, "light"), 2, false)
      assert.equal(await buttons(page, "light"), 0, "the labels replace the legend")
      checkLabels("dark-ar", await labels(page, "dark-ar"), 2, true)
      assert.equal(await buttons(page, "dark-ar"), 0)
      checkLabels("close", await labels(page, "close"), 2, false)
      checkLabels("close-ar", await labels(page, "close-ar"), 2, true)
      assert.equal((await labels(page, "many")).out.length, 0, "five series: no labels")
      assert.equal(await buttons(page, "many"), 5, "five series: the legend")
    } else {
      // Too narrow for the labels: the legend above the plot, in both directions.
      for (const id of ["light", "dark-ar", "close", "close-ar"]) {
        assert.equal((await labels(page, id)).out.length, 0, id + " at 320px: no labels")
        assert.equal(await buttons(page, id), 2, id + " at 320px: the legend")
        assert.ok(await page.evaluate(id => document.querySelector("#" + id + " [role=group]").compareDocumentPosition(document.querySelector("#" + id + "-plot")) & Node.DOCUMENT_POSITION_FOLLOWING, id), id + ": the legend is above the plot")
      }
    }
    if (process.env.SHOTS) {
      for (const id of ["light", "dark-ar", "close", "close-ar", "many"]) {
        await page.locator("#wrap-" + id).screenshot({ path: join(process.env.SHOTS, id + "-" + width + ".png") })
      }
    }
    await context.close()
  }
  // The five-series chart is reported in development, which is the one message expected.
  assert.ok(errors.some(e => /LegendInline labels at most 4 series/.test(e)), "the development check for five series")
  assert.deepEqual(errors.filter(e => !/LegendInline labels at most 4 series/.test(e)), [], "console errors, warnings or page errors")
  console.log("endlabels: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
