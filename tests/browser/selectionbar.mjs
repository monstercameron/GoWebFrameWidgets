// Checks SelectionBar and the RecordRow it works with in Chromium: that a fixed bar sits at
// the bottom edge over a BottomBar and without one and leaves the end of the page clear, that
// Escape closes it and gives the focus back, but not before an open menu or dialog has used the
// key, that the buttons are disabled while nothing is chosen, that the count is a live region
// that follows the selection, that a key that leaves the list leaves the selection, and that a
// row's title is a link or a button whose target covers the text and not the row's actions.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-selectionbar-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./selectionbar"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Selection bar</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(width, route = "/", height = 800) {
    const context = await browser.newContext({ viewport: { width, height } })
    await context.route(/.*/, r => r.request().url().startsWith(origin) ? r.continue() : r.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#select").waitFor()
    return { context, page }
  }
  const box = locator => locator.boundingBox()
  const focused = page => page.evaluate(() => document.activeElement.id)
  const bar = page => page.locator("#bar")
  const count = page => page.locator("#bar [role=status]")
  const tick = page => page.evaluate(() => new Promise(r => setTimeout(r, 120)))
  const scrollToEnd = page => page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))

  const phone = await open(390)
  const p = phone.page
  await check("the bar is not shown until selecting is on", async () => {
    assert.equal(await bar(p).isVisible(), false)
  })
  await p.locator("#select").click()
  await bar(p).waitFor()

  await check("the bar is fixed above the BottomBar, not over it", async () => {
    assert.equal(await bar(p).evaluate(el => getComputedStyle(el).position), "fixed")
    const rect = await box(bar(p))
    const nav = await box(p.locator("#bottom"))
    assert.ok(Math.abs(rect.y + rect.height - nav.y) < 1, `bar ends at ${rect.y + rect.height}, the BottomBar starts at ${nav.y}`)
    assert.ok(rect.x <= 0.5 && rect.x + rect.width >= 389.5, `bar spans ${rect.x}..${rect.x + rect.width}`)
  })
  await check("the end of the page stays clear of the bar and the BottomBar", async () => {
    await scrollToEnd(p)
    await tick(p)
    const rect = await box(bar(p))
    const end = await box(p.locator("#end"))
    assert.ok(end.y + end.height <= rect.y + 0.5, `the last line ends at ${end.y + end.height}, under the bar at ${rect.y}`)
  })
  await check("the buttons are disabled while nothing is chosen, and the count says so", async () => {
    assert.equal(await count(p).textContent(), "Nothing selected")
    assert.equal(await p.getByRole("button", { name: "Mark done" }).isDisabled(), true)
    assert.equal(await p.getByRole("button", { name: "Move" }).isDisabled(), true)
  })
  await check("the count is a polite live region that follows the selection", async () => {
    assert.equal(await count(p).getAttribute("aria-live"), "polite")
    await p.locator("#row-r1-select").scrollIntoViewIfNeeded()
    await p.getByRole("checkbox", { name: "Bill r1", exact: true }).click()
    assert.equal(await count(p).textContent(), "1 selected")
    assert.equal(await p.getByRole("button", { name: "Mark done" }).isDisabled(), false)
    await p.getByRole("button", { name: "Mark done" }).click()
    assert.equal(await p.locator("#done").textContent(), "done:r1")
  })
  await check("Select all chooses every key and then clears them", async () => {
    await p.getByRole("button", { name: "Select all" }).click()
    assert.equal(await count(p).textContent(), "40 selected")
    await p.getByRole("button", { name: "Clear selection" }).click()
    assert.equal(await count(p).textContent(), "Nothing selected")
  })
  await check("a key that leaves the list leaves the selection", async () => {
    await p.getByRole("checkbox", { name: "Bill r3", exact: true }).click()
    await p.getByRole("checkbox", { name: "Bill r4", exact: true }).click()
    assert.equal(await count(p).textContent(), "2 selected")
    await p.locator("#drop").click()
    assert.equal(await count(p).textContent(), "1 selected")
  })
  await check("a menu reports its entry with the chosen keys", async () => {
    await p.getByRole("button", { name: "Move" }).click()
    await p.getByRole("menuitem", { name: "To account A" }).click()
    assert.equal(await p.locator("#done").textContent(), "move-a:r4")
  })
  await check("Escape closes an open menu first and leaves the bar open", async () => {
    await p.getByRole("button", { name: "Move" }).click()
    await p.getByRole("menuitem", { name: "To account A" }).waitFor()
    await p.keyboard.press("Escape")
    await p.getByRole("menuitem", { name: "To account A" }).waitFor({ state: "detached" })
    assert.equal(await bar(p).isVisible(), true, "the bar closed with the menu")
  })
  await check("Escape closes an open dialog first and leaves the bar open", async () => {
    await p.locator("#dlg").click()
    await p.locator('[role="dialog"]').waitFor()
    await p.keyboard.press("Escape")
    await p.locator('[role="dialog"]').waitFor({ state: "detached" })
    assert.equal(await bar(p).isVisible(), true, "the bar closed with the dialog")
  })
  await check("Escape closes the bar and gives the focus back to where selecting began", async () => {
    await p.getByRole("button", { name: "Mark done" }).focus()
    await p.keyboard.press("Escape")
    await bar(p).waitFor({ state: "hidden" })
    assert.equal(await focused(p), "select")
  })
  await check("the page keeps no room for a closed bar", async () => {
    await tick(p)
    assert.equal(await p.evaluate(() => getComputedStyle(document.body).paddingBottom), "0px")
  })
  await check("the close button closes it too, for a phone with no Escape", async () => {
    await p.locator("#select").click()
    await p.getByRole("button", { name: "Close selection" }).click()
    await bar(p).waitFor({ state: "hidden" })
  })
  await phone.context.close()

  const plain = await open(390, "/plain")
  await check("without a BottomBar the bar sits on the bottom edge", async () => {
    await plain.page.locator("#select").click()
    await bar(plain.page).waitFor()
    const rect = await box(bar(plain.page))
    assert.ok(Math.abs(rect.y + rect.height - 800) < 1, `bar ends at ${rect.y + rect.height}, the screen at 800`)
    await scrollToEnd(plain.page)
    await tick(plain.page)
    const end = await box(plain.page.locator("#end"))
    assert.ok(end.y + end.height <= (await box(bar(plain.page))).y + 0.5, "the bar covers the end of the page")
  })
  await plain.context.close()

  const wide = await open(1280)
  const w = wide.page
  await check("from the medium width up the bar sits in the page", async () => {
    await w.locator("#select").click()
    await bar(w).waitFor()
    assert.equal(await bar(w).evaluate(el => getComputedStyle(el).position), "static")
    assert.equal(await w.evaluate(() => getComputedStyle(document.body).paddingBottom), "0px")
  })
  await check("a link title's target covers the text but not the row's actions", async () => {
    const link = w.locator("#row-r1 a[data-row-link]")
    assert.equal(await link.count(), 1)
    const hit = async (row, text) => {
      const rect = await box(w.locator(row).getByText(text, { exact: false }).first())
      return w.evaluate(([x, y]) => { const el = document.elementFromPoint(x, y); return el && (el.closest("[data-row-link]") ? "title" : el.closest("button") ? "button:" + el.closest("button").textContent.trim() : "other") }, [rect.x + rect.width / 2, rect.y + rect.height / 2])
    }
    assert.equal(await hit("#row-r1", "A line of text under the title of r1"), "title")
    assert.equal(await hit("#row-r1", "Edit r1"), "button:Edit r1")
  })
  await check("a button title opens the record in place", async () => {
    await w.locator("#row-r2 button[data-row-link]").click()
    assert.equal(await w.locator("#opened").textContent(), "r2")
  })
  await check("the metadata tone has an icon that is hidden from assistive technology", async () => {
    const meta = w.locator('#row-r1 [data-tone="warning"]')
    assert.equal(await meta.locator('[aria-hidden="true"]').textContent(), "!")
    assert.equal(await w.locator("#row-r2").getByText("Checked today").evaluate(el => el.closest("[data-tone]") === null || el.closest("#row-r2 [data-tone]") === null), true)
  })
  await wide.context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("Selection bar checks passed")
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
