// Checks Board with Lane in Chromium: at 390px one lane shows under a switch that names each
// lane and its card count, the hidden lanes are out of the accessibility tree and out of reach
// of the arrow keys but stay in the move menu, and after a move the board stays on the lane with
// the focus on the next card; at 1280px every lane shows and the switch does not.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-boardlane-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./boardlane"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Board lanes</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, hasTouch: true })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const board = page.locator("#board")
  const switchButtons = page.locator("#board-lanes button")
  const sections = board.locator("section")
  const handle = (lane, i) => page.locator("#board-" + lane + "-" + i + "-move")
  const names = () => switchButtons.evaluateAll(b => b.map(x => x.textContent.trim()))
  const pressed = () => switchButtons.evaluateAll(b => b.filter(x => x.getAttribute("aria-pressed") === "true").map(x => x.textContent.trim()))
  const shownLanes = () => sections.evaluateAll(s => s.filter(x => getComputedStyle(x).display !== "none").map(x => x.querySelector("h2").textContent.replace(/\d+$/, "").trim()))
  const focusedLabel = () => page.evaluate(() => document.activeElement.getAttribute("aria-label") || document.activeElement.id)
  const status = () => board.getByRole("status").textContent()
  const axeCheck = async () => {
    await page.addScriptTag({ content: axeSource })
    const found = await page.evaluate(async () => (await axe.run({ include: [["#board"], ["#board-lanes"]] }, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  const moveTo = async (lane, i, target) => {
    await handle(lane, i).locator("..").getByRole("button", { name: "Move to" }).click()
    await page.getByRole("menuitem", { name: target, exact: true }).click()
  }

  await check("1280px: every lane shows and the switch does not", async () => {
    assert.deepEqual(await shownLanes(), ["High", "Waiting on a reply from the supplier", "Low"])
    assert.equal(await switchButtons.first().isVisible(), false)
    assert.equal(await board.evaluate(el => getComputedStyle(el).gridTemplateColumns.split(" ").length), 3)
  })

  await check("1280px: a move keeps the focus on the card, in its new lane", async () => {
    await moveTo("high", 0, "Low")
    await handle("low", 0).waitFor()
    assert.equal(await focusedLabel(), "Move a")
    assert.match(await status(), /Low/)
    await moveTo("low", 0, "High")
    await handle("high", 2).waitFor()
    assert.equal(await focusedLabel(), "Move a")
  })

  await page.setViewportSize({ width: 390, height: 800 })

  await check("390px: one lane shows under a switch that names each lane and its count", async () => {
    assert.deepEqual(await names(), ["High, 3 cards", "Waiting on a reply from the supplier, 1 card", "Low, 0 cards"])
    assert.deepEqual(await pressed(), ["High, 3 cards"])
    assert.deepEqual(await shownLanes(), ["High"])
    assert.equal(await board.evaluate(el => getComputedStyle(el).gridTemplateColumns.split(" ").length), 1)
  })

  await check("390px: hidden lanes are out of the accessibility tree and out of the tab order", async () => {
    assert.equal(await page.getByRole("heading", { name: /Waiting/ }).count(), 0)
    assert.equal(await handle("waiting", 0).isVisible(), false)
    assert.equal(await board.getByRole("list").count(), 1)
    await axeCheck()
  })

  await check("320px: a long lane name wraps and the page does not scroll sideways", async () => {
    await page.setViewportSize({ width: 320, height: 800 })
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth), true)
    await page.setViewportSize({ width: 390, height: 800 })
  })

  await check("390px: arrows cannot move a card onto a hidden lane", async () => {
    await handle("high", 0).focus()
    await page.keyboard.press("Space")
    await page.keyboard.press("ArrowRight")
    await page.keyboard.press("ArrowRight")
    assert.equal(await board.locator("[data-drop=true]").count(), 1)
    assert.equal(await board.locator("section:not([data-shown=false]) [data-drop=true]").count(), 1, "the drop target is the shown lane")
    await page.keyboard.press("Escape")
    assert.deepEqual(await names(), ["High, 3 cards", "Waiting on a reply from the supplier, 1 card", "Low, 0 cards"])
  })

  await check("390px: all lanes are in the move menu; the board stays, announces and focuses the next card", async () => {
    await handle("high", 0).locator("..").getByRole("button", { name: "Move to" }).click()
    assert.deepEqual(await page.getByRole("menuitem").evaluateAll(m => m.map(x => x.textContent.trim())), ["Waiting on a reply from the supplier", "Low"])
    await page.getByRole("menuitem", { name: "Low", exact: true }).click()
    await page.waitForFunction(() => document.querySelector("#board-lanes button").textContent.includes("2 cards"))
    assert.deepEqual(await shownLanes(), ["High"])
    assert.match(await status(), /Low/)
    assert.equal(await focusedLabel(), "Move c", "the next card")
    assert.equal(await page.locator("#lane").textContent(), "high")
  })

  // The round trip at 1280px left the cards in the order b, c, a.
  await check("390px: the last card hands the focus to the previous one, an empty lane to the switch", async () => {
    await moveTo("high", 1, "Low")
    await page.waitForFunction(() => document.querySelector("#board-lanes button").textContent.includes("1 card"))
    assert.equal(await focusedLabel(), "Move c", "the previous card")
    await moveTo("high", 0, "Low")
    await page.waitForFunction(() => document.querySelector("#board-lanes button").textContent.includes("0 cards"))
    assert.equal(await page.evaluate(() => document.activeElement.closest("#board-lanes") !== null && document.activeElement.getAttribute("aria-pressed")), "true", "the switch")
    assert.match(await board.locator("section:not([data-shown=false]) li").first().textContent(), /Drop a card here/)
  })

  await check("390px: the switch picks the lane, and a lane that is not there shows the first", async () => {
    await switchButtons.nth(2).click()
    assert.deepEqual(await shownLanes(), ["Low"])
    assert.equal(await page.locator("#lane").textContent(), "low")
    assert.deepEqual(await pressed(), ["Low, 3 cards"])
    await page.locator("#bad").click()
    assert.deepEqual(await shownLanes(), ["High"])
    assert.deepEqual(await pressed(), ["High, 0 cards"])
  })

  await check("1280px again: every lane shows and the switch is gone", async () => {
    await page.setViewportSize({ width: 1280, height: 800 })
    assert.deepEqual(await shownLanes(), ["High", "Waiting on a reply from the supplier", "Low"])
    assert.equal(await switchButtons.first().isVisible(), false)
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("boardlane: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
