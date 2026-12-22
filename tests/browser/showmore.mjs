// Checks ShowMore, a capped List and a capped IndexList in Chromium: the button's
// aria-expanded and aria-controls, focus that stays on the button when the rows open,
// focus that moves to the button when Escape closes the rows from inside them, and the
// arrow, Home and End keys that never land on a hidden row.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-showmore-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./showmore"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Show more</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const focused = () => page.evaluate(() => document.activeElement.id || document.activeElement.textContent)
  const shown = selector => page.locator(selector + ":visible").count()

  await check("closed: the first rows show, the button names the rest", async () => {
    await page.locator("#gauges-more").waitFor()
    assert.equal(await shown("#gauges li"), 2)
    assert.equal(await page.locator("#gauges-more").textContent(), "Show 3 more")
    assert.equal(await page.locator("#gauges-more").getAttribute("aria-expanded"), "false")
    assert.equal(await page.locator("#gauges-more").getAttribute("aria-controls"), "gauges")
    assert.equal(await shown("#more-items p"), 2)
    assert.equal(await page.locator("#more-more").getAttribute("aria-controls"), "more-items")
    assert.equal(await shown("#index li"), 1)
    assert.equal(await page.locator("#index-more").textContent(), "Show 2 more")
  })

  await check("opening keeps focus on the button and shows every row", async () => {
    await page.locator("#gauges-more").click()
    assert.equal(await page.locator("#gauges-more").getAttribute("aria-expanded"), "true")
    assert.equal(await page.locator("#gauges-more").textContent(), "Show less")
    assert.equal(await shown("#gauges li"), 5)
    assert.equal(await focused(), "gauges-more")
  })

  await check("the arrow keys reach a row that was hidden, and Escape closes the rows and keeps focus", async () => {
    await page.locator("#gauges li").nth(0).focus()
    for (let i = 0; i < 3; i++) await page.keyboard.press("ArrowDown")
    assert.equal(await page.locator("#gauges li").nth(3).evaluate(el => el === document.activeElement), true)
    await page.keyboard.press("Escape")
    assert.equal(await page.locator("#gauges-more").getAttribute("aria-expanded"), "false")
    assert.equal(await focused(), "gauges-more")
    assert.equal(await shown("#gauges li"), 2)
  })

  await check("closed: arrows, Home and End only land on the rows shown", async () => {
    await page.locator("#gauges li").nth(0).focus()
    const seen = new Set()
    for (let i = 0; i < 6; i++) {
      await page.keyboard.press("ArrowDown")
      seen.add(await page.evaluate(() => [...document.querySelectorAll("#gauges li")].indexOf(document.activeElement)))
    }
    assert.deepEqual([...seen].sort(), [0, 1], "arrows reached a hidden row")
    await page.keyboard.press("End")
    assert.equal(await page.evaluate(() => [...document.querySelectorAll("#gauges li")].indexOf(document.activeElement)), 1)
    await page.keyboard.press("Home")
    assert.equal(await page.evaluate(() => [...document.querySelectorAll("#gauges li")].indexOf(document.activeElement)), 0)
  })

  await check("the button opens from the keyboard and focus stays on it", async () => {
    await page.locator("#gauges-more").focus()
    await page.keyboard.press("Enter")
    assert.equal(await shown("#gauges li"), 5)
    assert.equal(await focused(), "gauges-more")
  })

  await check("ShowMore: Escape from a row removes the rows and keeps focus on the button", async () => {
    await page.locator("#more-more").click()
    assert.equal(await shown("#more-items p"), 5)
    await page.locator("#more-items p").nth(3).focus()
    await page.keyboard.press("Escape")
    assert.equal(await page.locator("#more-items p").count(), 2)
    assert.equal(await page.locator("#more-more").getAttribute("aria-expanded"), "false")
    assert.equal(await focused(), "more-more")
  })

  await check("IndexList: the button opens the entries and the first stays focused on it", async () => {
    await page.locator("#index-more").click()
    assert.equal(await shown("#index li"), 3)
    assert.equal(await page.locator("#index-more").getAttribute("aria-expanded"), "true")
    assert.equal(await focused(), "index-more")
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("showmore: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
