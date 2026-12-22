// Checks the folded FilterBar in Chromium at 320px: the search and the counted button
// share a line without sideways scroll, the search applies on its own and leaves a draft
// in the drawer alone, Apply and Cancel keep their meaning, and Live applies at once.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-filterbar-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./filterbar"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Filter bar</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 320, height: 700 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const drawer = page.locator('[role="dialog"]')
  const held = page.locator("#held-state")
  const live = page.locator("#live-state")
  const axeCheck = async () => {
    // A button that was just pressed fades to its colours; axe reads them at rest.
    await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
    const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  const rest = () => drawer.evaluate(el => Promise.all(el.getAnimations().map(a => a.finished)))
  const closeDrawer = async () => {
    await page.keyboard.press("Escape")
    await drawer.waitFor({ state: "detached" })
  }
  await page.addScriptTag({ content: axeSource })

  await check("the search and the button share a line and nothing scrolls sideways", async () => {
    const search = await page.locator("#held").getByRole("searchbox").boundingBox()
    const button = await page.locator("#held-drawer").boundingBox()
    assert.ok(Math.abs(search.y + search.height - (button.y + button.height)) < 4, "same line: " + JSON.stringify({ search, button }))
    assert.ok(button.x + button.width <= 320 && search.x + search.width <= button.x + 1, "both fit in 320px")
    assert.ok(search.width >= 120, "the search keeps a usable width: " + search.width)
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 320, "sideways scroll")
    assert.equal(await page.locator("#held-drawer").textContent(), "Filters")
  })

  await check("the search applies on its own, without opening the drawer", async () => {
    await page.locator("#held").getByRole("searchbox").fill("rent")
    await page.waitForFunction(() => document.getElementById("held-state").textContent === "q=rent")
  })

  await check("a draft in the drawer is not applied until Apply, and Cancel drops it", async () => {
    await page.locator("#held-drawer").click()
    await drawer.waitFor()
    await rest()
    await drawer.getByRole("button", { name: "Maya" }).click()
    await drawer.getByLabel("Period").selectOption("month")
    assert.equal(await held.textContent(), "q=rent")
    await axeCheck()
    await drawer.getByRole("button", { name: "Discard changes" }).click()
    await drawer.waitFor({ state: "detached" })
    assert.equal(await held.textContent(), "q=rent")
    assert.equal(await page.locator("#held-drawer").textContent(), "Filters")
  })

  await check("Apply commits the draft and the button counts the facets", async () => {
    await page.locator("#held-drawer").click()
    await drawer.waitFor()
    await rest()
    await drawer.getByRole("button", { name: "Maya" }).click()
    await drawer.getByLabel("Period").selectOption("quarter")
    await drawer.getByRole("button", { name: "Apply filters" }).click()
    await drawer.waitFor({ state: "detached" })
    assert.equal(await held.textContent(), "q=rent&facet.owner=maya&facet.period=quarter")
    assert.equal(await page.locator("#held-drawer").textContent(), "Filters, 2 on")
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 320, "sideways scroll with the count")
  })

  await check("searching again keeps the applied facets", async () => {
    await page.locator("#held").getByRole("searchbox").fill("rent due")
    await page.waitForFunction(() => document.getElementById("held-state").textContent.endsWith("&facet.owner=maya&facet.period=quarter") && document.getElementById("held-state").textContent.startsWith("q=rent"))
  })

  await check("Live applies each change at once and has no Apply", async () => {
    await page.locator("#live-drawer").click()
    await drawer.waitFor()
    await rest()
    await drawer.getByRole("button", { name: "Alex" }).click()
    await page.waitForFunction(() => document.getElementById("live-state").textContent === "facet.owner=alex")
    await drawer.getByLabel("Period").selectOption("month")
    await page.waitForFunction(() => document.getElementById("live-state").textContent === "facet.owner=alex&facet.period=month")
    assert.equal(await drawer.getByRole("button", { name: "Apply filters" }).count(), 0)
    await drawer.getByRole("button", { name: "Clear" }).click()
    await page.waitForFunction(() => document.getElementById("live-state").textContent === "facet.owner=alex")
    await axeCheck()
    await closeDrawer()
    assert.equal(await page.locator("#live-drawer").textContent(), "Filters, 1 on")
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("filterbar: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
