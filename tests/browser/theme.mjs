// Checks ds.Bind in Chromium: a configuration that changes at runtime reaches the page's
// controls, the tokens built from other tokens, and a dialog, in each colour mode, and a
// configuration that is not valid changes nothing.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-theme-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./theme"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const files = {
  "/app.wasm": ["application/wasm", await readFile(wasm)],
  "/exec.js": ["text/javascript", await readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))],
}
const index = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Theme</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const server = createServer((req, res) => {
  const [type, body] = files[req.url] || ["text/html", index]
  res.writeHead(200, { "Content-Type": type })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const page = await browser.newPage({ reducedMotion: "reduce" })
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => { if (/panic:|fatal error:|gowebframewidgets:/.test(msg.text())) errors.push(msg.text()) })
  await page.goto("http://127.0.0.1:" + server.address().port)
  await page.waitForFunction(() => window.__FW_WASM_READY__)

  // look is what a button is drawn with: tokens read as a rule would use them.
  const look = id => page.locator("#" + id).evaluate(el => {
    const probe = document.createElement("i")
    el.append(probe)
    probe.style.cssText = "position: absolute; outline: var(--fw-line-focus); padding: var(--fw-pad-control-md)"
    const s = getComputedStyle(probe), out = { focus: s.outlineColor, pad: s.padding, radius: getComputedStyle(el).borderTopLeftRadius }
    probe.remove()
    return out
  })
  const stock = await look("open")
  await page.locator("#teal").click()
  const teal = await look("open")
  assert.equal(teal.focus, "rgb(15, 107, 107)", "a token built from the accent did not follow it")
  assert.notEqual(teal.pad, stock.pad, "the padding did not follow the density")
  assert.notEqual(teal.radius, stock.radius, "the corners did not change")

  await page.locator("#open").click()
  await page.locator("#inner").waitFor()
  assert.deepEqual(await look("inner"), teal, "the dialog is not drawn with the new configuration")
  await page.keyboard.press("Escape")
  await page.locator("#inner").waitFor({ state: "detached" })

  await page.locator("#bad").click()
  assert.deepEqual(await look("open"), teal, "a configuration that is not valid was applied")
  assert.equal(errors.filter(e => e.includes("last good configuration")).length, 1, "no warning for the bad configuration")

  await page.locator("#dark").click()
  assert.equal((await look("open")).focus, "rgb(92, 200, 192)", "the dark accent is not used in dark mode")
  await page.locator("#stock").click()
  const back = await look("open")
  assert.equal(back.pad, stock.pad)
  assert.equal(back.radius, stock.radius)

  assert.deepEqual(errors.filter(e => !e.includes("last good configuration")), [], "browser errors")
  console.log("Theme checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
