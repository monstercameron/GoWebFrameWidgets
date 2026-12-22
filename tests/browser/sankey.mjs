// Checks Sankey in Chromium at 1280 and 375 px, in the three colour modes and in Arabic: that
// FormatValue writes the amount in the tooltip, the announcement and the data table, that a
// node with a Slot has the colour of the Bar series with that slot, that no label is cut
// off, and that axe finds nothing.
// With SHOTS=<dir> it also writes a screenshot of each pair of charts.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-sankey-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./sankey"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Sankey</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []
const axe = await readFile(new URL("./node_modules/axe-core/axe.min.js", import.meta.url), "utf8")
const pairs = { "light-en": "Housing", "dark-en": "Housing", "contrast-en": "Housing", "light-ar": "السكن" }

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const width of [1280, 375]) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#bar-light-ar-plot svg").first().waitFor()
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), width + "px: the page scrolls sideways")
    for (const [id, home] of Object.entries(pairs)) {
      const name = id + " at " + width + "px"
      const plot = page.locator("#sankey-" + id + "-plot")
      await plot.focus()
      await plot.press("Home")
      const say = page.locator("#sankey-" + id + " [role=status]")
      await page.waitForFunction(id => document.querySelector("#sankey-" + id + " [role=status]").textContent.includes("¥14400"), id)
      assert.ok((await say.textContent()).includes(home), name + ": the announcement names the target")
      const tip = plot.locator("svg text", { hasText: "¥14400" })
      assert.equal(await tip.count(), 1, name + ": the tooltip has the formatted amount")
      const inside = await tip.evaluate(el => {
        const a = el.getBoundingClientRect(), b = el.closest("svg").getBoundingClientRect()
        return a.left >= b.left && a.right <= b.right && a.top >= b.top && a.bottom <= b.bottom
      })
      assert.ok(inside, name + ": the tooltip stays in the chart")
      const cut = await plot.evaluate(el => {
        const box = el.querySelector("svg").getBoundingClientRect()
        return [...el.querySelectorAll("svg text")].filter(t => { const r = t.getBoundingClientRect(); return r.left < box.left || r.right > box.right }).map(t => t.textContent)
      })
      assert.deepEqual(cut, [], name + ": labels cut off")
      const cells = await page.locator("#sankey-" + id + "-table tbody tr").allTextContents()
      assert.ok(cells.length === 2 && cells[0].includes("¥14400") && cells[1].includes("¥5600"), name + ": table " + cells)
      const colours = await page.evaluate(id => {
        const of = (chart, slot) => [...document.querySelectorAll("#" + chart + "-" + id + "-plot g[data-s='" + slot + "']")]
          .map(g => getComputedStyle(g).getPropertyValue("--s").trim())
        return [5, 7].map(slot => [of("sankey", slot), of("bar", slot)])
      }, id)
      for (const [sankey, bar] of colours) {
        assert.ok(sankey.length === 1 && bar.length > 0 && sankey[0] !== "" && sankey[0] === bar[0], name + ": colours " + JSON.stringify(colours))
      }
      assert.notEqual(colours[0][0][0], colours[1][0][0], name + ": the two pins differ")
      if (process.env.SHOTS) await page.locator("#wrap-" + id).screenshot({ path: join(process.env.SHOTS, id + "-" + width + ".png") })
    }
    await page.evaluate(axe)
    const failures = await page.evaluate(async () => (await window.axe.run("#main", { preload: false, runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] } }))
      .violations.map(v => [v.id, v.nodes[0].target, v.nodes[0].failureSummary]))
    assert.deepEqual(failures, [], width + "px accessibility")
    await context.close()
  }
  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("sankey: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
