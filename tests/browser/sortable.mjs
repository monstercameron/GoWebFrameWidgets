// Checks SortableList in Chromium: the move buttons with the focus that a move at an end
// of the list hands on, an order that arrives later and moves the rows instead of drawing
// them again, a grab that follows its item when the order changes, and the scrolling of a
// container and of the window while a drag is held near their edge. It runs on a 320px
// screen with a touch pointer, where the controls must still be at least 44px.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-sortable-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./sortable"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Sortable</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 320, height: 640 }, hasTouch: true, isMobile: true })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  await page.addScriptTag({ content: axeSource })
  const text = async id => (await page.locator("#" + id).textContent()).trim()
  const focused = () => page.evaluate(() => document.activeElement.id)
  const button = (list, i, part) => page.locator("#" + list + "-item-" + i + "-" + part)
  const live = list => page.locator("#" + list + ' [aria-live="polite"]')
  const frame = () => page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))

  await check("the controls are 44px and the list fits 320px", async () => {
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no horizontal overflow")
    for (const part of ["move", "up", "down"]) {
      const box = await button("short", 1, part).boundingBox()
      assert.ok(box.width >= 44 && box.height >= 44, part + " is " + box.width + "x" + box.height)
    }
    const found = await page.evaluate(async () => (await axe.run("#short", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  })

  await check("a button names its item and a move is announced once", async () => {
    assert.equal(await button("short", 1, "up").getAttribute("aria-label"), "Move up: Item 2")
    assert.equal(await button("short", 1, "down").getAttribute("aria-label"), "Move down: Item 2")
    await button("short", 1, "down").tap()
    assert.equal(await text("order"), "Item 1,Item 3,Item 2,Item 4,Item 5")
    assert.equal(await focused(), "short-item-2-down", "the focus stays on the button that was pressed")
    assert.equal((await live("short").textContent()).trim(), "Item 2, position 3 of 5")
  })

  await check("the button that reaches an end hands its focus to the other one", async () => {
    await button("short", 2, "up").tap()
    await button("short", 1, "up").tap()
    assert.equal(await text("order"), "Item 2,Item 1,Item 3,Item 4,Item 5")
    assert.equal(await button("short", 0, "up").getAttribute("aria-disabled"), "true")
    assert.equal(await focused(), "short-item-0-down", "the focus is on the row, not on the body")
    await button("short", 0, "up").evaluate(el => el.click())
    assert.equal(await text("order"), "Item 2,Item 1,Item 3,Item 4,Item 5", "a button at the end does nothing")
    // At the other end.
    for (let i = 0; i < 4; i++) await button("short", i, "down").tap()
    assert.equal(await text("order"), "Item 1,Item 3,Item 4,Item 5,Item 2")
    assert.equal(await button("short", 4, "down").getAttribute("aria-disabled"), "true")
    assert.equal(await focused(), "short-item-4-up")
  })

  await check("an order that arrives later keeps the rows, the focus and the live region", async () => {
    await page.locator("#later").tap()
    await page.evaluate(() => {
      for (const el of document.querySelectorAll("#short li:not([aria-live])")) el.__mark = el.querySelector(":scope > div > span").textContent
      window.__live = document.querySelector('#short [aria-live="polite"]')
    })
    const moved = button("short", 4, "up")
    await moved.tap()
    assert.equal(await text("order"), "Item 1,Item 3,Item 4,Item 5,Item 2", "nothing changed yet")
    await page.locator("#arrive").evaluate(el => el.click())
    await frame()
    assert.equal(await text("order"), "Item 1,Item 3,Item 4,Item 2,Item 5")
    assert.equal(await focused(), "short-item-3-up", "the focus follows the button that was pressed")
    const kept = await page.evaluate(() => [...document.querySelectorAll("#short li:not([aria-live])")].filter(el => el.__mark).map(el => el.__mark + "|" + el.querySelector(":scope > div > span").textContent))
    assert.deepEqual(kept, ["Item 1", "Item 3", "Item 4", "Item 2", "Item 5"].map(s => s + "|" + s), "every row is the one that was there before, in its new place")
    assert.equal(await page.evaluate(() => window.__live === document.querySelector('#short [aria-live="polite"]')), true, "the live region is the same element")
    assert.equal((await live("short").textContent()).trim(), "Item 2, position 4 of 5")
    await page.locator("#later").tap()
  })

  await check("a grab follows its item when the order changes under it", async () => {
    const handle = button("short", 1, "move")
    await handle.focus()
    await handle.press("Space")
    assert.equal(await handle.getAttribute("aria-pressed"), "true")
    await page.locator("#rotate").evaluate(el => el.click())
    await frame()
    assert.equal(await text("order"), "Item 3,Item 4,Item 2,Item 5,Item 1")
    const held = button("short", 0, "move")
    assert.equal(await held.getAttribute("aria-pressed"), "true", "the grab moved with its item, Item 3")
    assert.equal(await page.locator('#short [aria-pressed="true"]').count(), 1)
    await held.focus()
    await held.press("ArrowDown")
    await held.press("Enter")
    assert.equal(await text("order"), "Item 4,Item 3,Item 2,Item 5,Item 1", "the item that was grabbed is the one that moved")
  })

  await check("a drag near the edge of its container scrolls the container", async () => {
    await page.locator("#box").evaluate(el => el.scrollIntoView({ block: "center" }))
    const start = await button("boxed", 0, "move").boundingBox()
    const box = await page.locator("#box").boundingBox()
    await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2)
    await page.mouse.down()
    await page.mouse.move(start.x + start.width / 2, box.y + box.height - 8, { steps: 6 })
    await page.waitForFunction(() => document.querySelector("#box").scrollTop > 100)
    const bottom = await page.locator("#box").evaluate(el => el.scrollTop)
    await page.mouse.move(start.x + start.width / 2, box.y + 8, { steps: 6 })
    await page.waitForFunction(top => document.querySelector("#box").scrollTop < top, bottom)
    await page.mouse.move(start.x + start.width / 2, box.y + box.height - 8, { steps: 6 })
    await page.waitForFunction(() => document.querySelector("#box").scrollTop + document.querySelector("#box").clientHeight >= document.querySelector("#box").scrollHeight - 1)
    await page.mouse.up()
    assert.match(await text("boxed-order"), /,Item 1$/, "the item was dragged to the far end of a list longer than its container")
  })

  await check("a drag near the edge of the window scrolls the window", async () => {
    await page.evaluate(() => scrollTo(0, 0))
    await page.locator("#paged").evaluate(el => el.scrollIntoView({ block: "start" }))
    const before = await page.evaluate(() => scrollY)
    const start = await button("paged", 0, "move").boundingBox()
    await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2)
    await page.mouse.down()
    await page.mouse.move(start.x + start.width / 2, 632, { steps: 6 })
    await page.waitForFunction(y => scrollY > y + 150, before)
    await page.mouse.up()
    assert.notEqual(await text("paged-order").then(s => s.split(",")[0]), "Item 1", "the first item moved down")
  })

  assert.deepEqual(errors, [])
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
