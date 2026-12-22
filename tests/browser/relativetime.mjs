// Checks RelativeTime in Chromium: the text and exact moment appear on mount, the
// timer moves an age on once it is old enough to count, and the element can be
// removed without a console error. The page loads no third-party resources.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-relativetime-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./relativetime"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Relative time</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const page = await (await browser.newContext({ viewport: { width: 800, height: 600 } })).newPage()
  page.on("console", m => { if (m.type() === "error" || m.type() === "warning") errors.push(m.text()) })
  page.on("pageerror", e => errors.push(String(e)))
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__ === true, undefined, { timeout: 30000 })

  await page.waitForFunction(() => document.getElementById("fresh")?.textContent === "Updated 4 minutes ago", undefined, { timeout: 10000 })
  const exact = await page.evaluate(() => {
    const el = document.getElementById("fresh")
    return { datetime: el.getAttribute("datetime"), title: el.getAttribute("title"), tag: el.tagName }
  })
  assert.equal(exact.tag, "TIME")
  assert.ok(exact.title, "the exact moment is in title")
  const age = Math.abs(Date.now() - Date.parse(exact.datetime) - 4 * 60 * 1000)
  assert.ok(age < 60 * 1000, `datetime ${exact.datetime} is four minutes before now`)

  // Under a minute the text says so, and the timer moves it on once it counts.
  assert.equal(await page.textContent("#just"), "just now")
  await page.waitForFunction(() => document.getElementById("just")?.textContent === "1 minute ago", undefined, { timeout: 15000 })

  // Removing the element lets it go, and nothing errors afterwards.
  await page.click("#remove")
  await page.waitForFunction(() => document.getElementById("gone") === null)
  await page.waitForTimeout(200)
  assert.deepEqual(errors, [], "console errors or warnings")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
console.log("relativetime ok")
