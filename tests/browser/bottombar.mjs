// Checks the BottomBar in Chromium: that it is fixed to the bottom edge and hidden from
// the medium width up, that the page keeps its last row and footer clear of it at the end
// of the scroll, that a toast sits above it, that it publishes its height and that the
// items run right to left. Nothing leaves the machine: every other origin is refused.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-bottombar-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./bottombar"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Bottom bar</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(width, height = 800) {
    const context = await browser.newContext({ viewport: { width, height } })
    await context.route(/.*/, route => route.request().url().startsWith(origin) ? route.continue() : route.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#bottom").waitFor({ state: "attached" })
    return { context, page }
  }
  const box = locator => locator.boundingBox()
  const bar = page => page.locator("nav[data-bottom-bar]")
  const scrollToEnd = page => page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))

  // 390: the bar sits on the bottom edge, and the page keeps its end clear of it.
  const phone = await open(390)
  const p = phone.page
  await check("the bar is fixed to the bottom edge at 390", async () => {
    const rect = await box(bar(p))
    const viewport = await p.evaluate(() => innerHeight)
    assert.ok(Math.abs(rect.y + rect.height - viewport) < 1, `bar bottom ${rect.y + rect.height}, viewport ${viewport}`)
    assert.ok(Math.abs(rect.height - 56) < 1, `bar height ${rect.height}, want the 3.5rem token (56px)`)
    assert.equal(await p.evaluate(() => getComputedStyle(document.getElementById("bottom")).position), "fixed")
  })
  await check("the root publishes the bar height at 390", async () => {
    const space = await p.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--w-bottom-bar-space").trim())
    assert.notEqual(space, "", "--w-bottom-bar-space is not set on the root")
  })
  await check("the link for the current page is marked", async () => {
    assert.equal(await p.getByRole("link", { name: "Home", exact: true }).getAttribute("aria-current"), "page")
    assert.equal(await p.locator('#bottom a[href$="/other"]').getAttribute("aria-current"), null)
  })
  await check("a page below a section marks the section, and not Home", async () => {
    await p.evaluate(() => { location.hash = "#/other/deep" })
    await p.waitForFunction(() => document.querySelector('#bottom a[href$="/other"]').getAttribute("aria-current") === "page")
    assert.equal(await p.locator('#bottom a[aria-current="page"]').count(), 1)
    await p.evaluate(() => { location.hash = "#/" })
    await p.locator("#last-row").waitFor()
  })
  await check("the last row and the footer are not covered at the end of the scroll", async () => {
    await scrollToEnd(p)
    const bottom = await box(bar(p))
    for (const selector of ["#last-row", "#foot"]) {
      const rect = await box(p.locator(selector))
      assert.ok(rect.y + rect.height <= bottom.y + 0.5, `${selector} ends at ${rect.y + rect.height}, under the bar at ${bottom.y}`)
    }
    const covered = await p.evaluate(() => {
      const r = document.getElementById("last-row").getBoundingClientRect()
      return document.getElementById("bottom").contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2))
    })
    assert.equal(covered, false, "the bar paints over the last row")
  })
  await check("a toast sits above the bar", async () => {
    await p.locator("#show-toast").click()
    const text = await box(p.getByRole("region", { name: "Notifications" }).getByText("Saved", { exact: true }))
    const bottom = await box(bar(p))
    assert.ok(text.y + text.height <= bottom.y, `toast ends at ${text.y + text.height}, over the bar at ${bottom.y}`)
  })
  await check("the bar's labels stay visible and its items stay inside it", async () => {
    for (const item of await p.locator("#bottom li").all()) {
      const rect = await box(item)
      const barRect = await box(bar(p))
      assert.ok(rect.x >= barRect.x && rect.x + rect.width <= barRect.x + barRect.width + 0.5, "an item sticks out of the bar")
    }
    assert.ok(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
  })
  await check("the items run right to left in Arabic", async () => {
    await p.locator("#to-arabic").click()
    await p.waitForFunction(() => document.documentElement.dir === "rtl")
    const lefts = await p.evaluate(() => [...document.querySelectorAll("#bottom li")].map(li => li.getBoundingClientRect().left))
    assert.equal(lefts.length, 3)
    assert.ok(lefts[0] > lefts[1] && lefts[1] > lefts[2], `left edges ${lefts}, want the first item on the right`)
  })
  await phone.context.close()

  // 320: a long label does not widen the page or push the bar off the screen.
  const narrow = await open(320)
  await check("a long label does not break the bar at 320", async () => {
    const rect = await box(bar(narrow.page))
    assert.ok(rect.width <= 320 + 0.5 && rect.x >= 0, `bar ${rect.x}..${rect.x + rect.width} on a 320 screen`)
    assert.ok(await narrow.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways at 320")
  })
  await narrow.context.close()

  // 1280: the bar is hidden and adds no room.
  const wide = await open(1280)
  const w = wide.page
  await check("the bar is hidden and adds no space at 1280", async () => {
    assert.equal(await bar(w).isVisible(), false)
    assert.equal(await w.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--w-bottom-bar-space").trim()), "")
    assert.equal(await w.evaluate(() => getComputedStyle(document.getElementById("shell")).paddingBottom), "0px")
  })
  await wide.context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("Bottom bar checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}

async function check(name, run) {
  try {
    await run()
  } catch (e) {
    throw new Error(name + "\n" + [...errors].join("\n"), { cause: e })
  }
}
