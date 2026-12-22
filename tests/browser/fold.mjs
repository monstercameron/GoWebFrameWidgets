// Checks Form folds in Chromium: the folded fields leave the tab order and the accessibility
// tree, keep their values, and a field rejected by validation, by OnSubmit or by a link in the
// error summary opens its fold before it takes focus.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-fold-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./fold"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Fold</title><div id="app"></div><script src="/exec.js"></script>' +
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

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const focused = () => page.evaluate(() => document.activeElement.id)
  const fold = page.locator("h4 button", { hasText: "More" })
  const submit = page.locator('button[type="submit"]')
  const shown = id => page.locator("#" + id).isVisible()
  const close = async () => {
    if ((await fold.getAttribute("aria-expanded")) === "true") await fold.click()
    assert.equal(await fold.getAttribute("aria-expanded"), "false")
  }

  await check("a closed fold: a button in the heading, its fields out of display and the tab order", async () => {
    assert.equal(await page.locator("h4 button").count(), 1, "only the folded heading has a button")
    assert.equal(await fold.getAttribute("aria-expanded"), "false")
    const group = await fold.getAttribute("aria-controls")
    assert.equal(await page.locator("#" + group).getAttribute("hidden"), "")
    assert.equal(await shown("f-rate"), false)
    assert.equal(await shown("f-owner"), true, "a field after a plain heading is outside the fold")
    await page.locator("#f-title").focus()
    const order = []
    for (let i = 0; i < 4; i++) {
      await page.keyboard.press("Tab")
      order.push(await page.evaluate(() => document.activeElement.id || document.activeElement.textContent.trim()))
    }
    assert.ok(!order.includes("f-rate") && !order.includes("f-note"), "tab order skips folded fields: " + order)
    assert.ok(order.some(x => x.startsWith("More")), "tab order reaches the fold button: " + order)
    const tree = await page.locator("form").ariaSnapshot()
    assert.ok(!tree.includes("Rate") && !tree.includes("Note"), "folded fields are not in the accessibility tree:\n" + tree)
    assert.ok(tree.includes("Owner"), "fields outside the fold are:\n" + tree)
  })

  await check("the button opens and closes the fold and reports it", async () => {
    await fold.click()
    assert.equal(await fold.getAttribute("aria-expanded"), "true")
    assert.equal(await shown("f-rate"), true)
    assert.equal((await page.locator("#state").textContent()).trim(), "open")
    await page.locator("#f-note").fill("kept")
    await close()
    assert.equal((await page.locator("#state").textContent()).trim(), "closed")
    await fold.click()
    assert.equal(await page.locator("#f-note").inputValue(), "kept", "a folded field keeps its value")
    await close()
  })

  await check("validation rejects a folded field: the fold opens, then the field takes focus", async () => {
    await page.locator("#f-title").fill("Gauge")
    await submit.click()
    await page.locator("#f-rate").waitFor({ state: "visible" })
    await page.waitForFunction(() => document.activeElement.id === "f-rate")
    assert.equal(await fold.getAttribute("aria-expanded"), "true")
    assert.equal(await shown("f-secret"), false, "a Hidden field in the fold stays hidden")
  })

  await check("a link in the error summary opens the fold", async () => {
    await close()
    const link = page.locator('[role="alert"] button', { hasText: "Rate" })
    await link.click()
    await page.waitForFunction(() => document.activeElement.id === "f-rate")
    assert.equal(await fold.getAttribute("aria-expanded"), "true")
  })

  await check("the error OnSubmit returns opens the fold of the field it names", async () => {
    await page.locator("#f-rate").fill("5")
    await page.locator("#f-note").fill("long")
    await close()
    await submit.click()
    await page.waitForFunction(() => document.activeElement.id === "f-note")
    assert.equal(await fold.getAttribute("aria-expanded"), "true")
    assert.match(await page.locator("form").innerText(), /Too long for the server/)
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("fold: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
