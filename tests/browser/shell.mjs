// Checks AppShell with a sticky NavBar, a NavRail and a BottomBar in Chromium: that a
// short page does not scroll, that the side is in the page only once while its narrow
// drawer opens, stands and closes, and that a drawn icon shows in the bottom bar.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-shell-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./shell"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Shell</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 1536, height: 960 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const toggles = () => page.locator("#side-mode").count()
  const drawer = page.locator('[role="dialog"]')

  await check("a short page beside a long rail does not scroll", async () => {
    const at = await page.evaluate(() => {
      const root = document.documentElement, rail = document.getElementById("rail").getBoundingClientRect()
      return { scroll: root.scrollHeight, client: root.clientHeight, bar: document.getElementById("bar").getBoundingClientRect().bottom, top: rail.top, bottom: rail.bottom, long: document.getElementById("rail").scrollHeight }
    })
    assert.ok(at.long > at.client, "the rail is longer than the screen: " + JSON.stringify(at))
    assert.equal(at.scroll, at.client, JSON.stringify(at))
    assert.ok(Math.abs(at.top - at.bar) < 0.1, "the rail starts where the bar ends: " + JSON.stringify(at))
  })

  await check("the column is in the page once on a wide screen", async () => assert.equal(await toggles(), 1))

  await page.setViewportSize({ width: 390, height: 800 })
  await check("the side is in the page once while the drawer opens, stands and closes", async () => {
    // Every change to the page is counted, so a second copy is seen however short it lives.
    await page.evaluate(() => {
      window.most = 0
      new MutationObserver(() => { window.most = Math.max(window.most, document.querySelectorAll("#side-mode").length) }).observe(document.body, { childList: true, subtree: true })
    })
    for (let i = 0; i < 2; i++) {
      await page.locator("#shell-side-trigger").click()
      await drawer.waitFor()
      assert.equal(await toggles(), 1)
      assert.ok(await page.locator("#side-mode").isVisible(), "the copy left is the drawer's")
      await page.keyboard.press("Escape")
      await drawer.waitFor({ state: "detached" })
    }
    assert.equal(await page.evaluate(() => window.most), 1)
    assert.equal(await page.evaluate(() => document.activeElement.id), "shell-side-trigger")
  })

  await check("a drawn icon stands in for the glyph in the bottom bar", async () => {
    const item = page.locator("#bottom").getByRole("link", { name: "Bills", exact: true })
    const icon = await item.locator("svg").boundingBox(), bar = await page.locator("#bottom").boundingBox()
    assert.ok(icon.width > 0 && icon.y >= bar.y && icon.y + icon.height <= bar.y + bar.height, JSON.stringify({ icon, bar }))
    assert.equal(await item.textContent(), "Bills")
  })

  await page.setViewportSize({ width: 1536, height: 960 })
  await check("the column comes back on a wide screen", async () => {
    await page.locator("#rail").waitFor()
    assert.equal(await toggles(), 1)
  })

  await check("a sticky NavRail stays pinned while scrolling a long page", async () => {
    await page.goto(origin + "/#/long")
    await page.waitForFunction(() => document.querySelector("h1")?.textContent === "A long page")
    const before = await page.evaluate(() => ({
      bar: document.getElementById("bar").getBoundingClientRect().bottom,
      rail: document.getElementById("rail").getBoundingClientRect().top,
      sideH: document.getElementById("rail").parentElement.getBoundingClientRect().height,
      mainH: document.querySelector("main").getBoundingClientRect().height,
    }))
    assert.ok(before.mainH > 1200, "page is tall enough to scroll: " + JSON.stringify(before))
    assert.ok(Math.abs(before.sideH - before.mainH) < 2, "side column stretches to main height: " + JSON.stringify(before))
    await page.evaluate(() => window.scrollTo(0, 600))
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const after = await page.evaluate(() => ({
      scrollY: window.scrollY,
      bar: document.getElementById("bar").getBoundingClientRect().bottom,
      rail: document.getElementById("rail").getBoundingClientRect().top,
    }))
    assert.ok(after.scrollY >= 590, "page scrolled: " + JSON.stringify(after))
    assert.ok(Math.abs(after.rail - after.bar) < 1, "rail stayed pinned beneath sticky bar: " + JSON.stringify(after))
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("shell: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
