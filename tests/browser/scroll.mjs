// Checks the scroll widgets in Chromium with the window and with a pane as the scroller:
// where BackToTop shows, where it moves the reader and focus, reduced motion, the offset
// above a bottom bar, and what the server's HTML holds before the client loads. Every
// request to another origin is refused, so nothing leaves the machine.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-scroll-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./scroll"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Scroll</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const url = new URL(req.url, "http://127.0.0.1")
  const [type, body] = files[url.pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port

  // open loads the fixture, window or pane, with its own context. JavaScript can be
  // turned off to see the server's HTML alone.
  async function open({ pane = false, reduced = false, js = true } = {}) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 700 }, reducedMotion: reduced ? "reduce" : "no-preference", javaScriptEnabled: js })
    await context.route(/.*/, route => (route.request().url().startsWith(origin) ? route.continue() : route.abort()))
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/" + (pane ? "?scroller=pane" : ""))
    if (js) await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page }
  }
  // settle waits for two animation frames, so every intersection callback that the
  // last scroll caused has run before the page is asked about it.
  const settle = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
  const button = page => page.getByRole("button", { name: "Back to top", exact: true })
  // scrollTo moves the scroller that the page uses: the window, or the pane.
  const scrollTo = (page, pane, top) => page.evaluate(({ pane, top }) => {
    const el = pane ? document.getElementById("pane") : window
    el.scrollTo({ top, behavior: "instant" })
  }, { pane, top })
  const scrollOf = (page, pane) => page.evaluate(pane => (pane ? document.getElementById("pane").scrollTop : window.scrollY), pane)
  // focusedIsMark reports whether focus sits on the mark: an empty, zero-size element
  // that can be focused but is not in the tab order.
  const focusedIsMark = page => page.evaluate(() => {
    const el = document.activeElement
    return el.getAttribute("tabindex") === "-1" && el.getBoundingClientRect().height === 0 && el.textContent === ""
  })

  await check("without JavaScript the button is hidden, and the mark is not a tab stop", async () => {
    const { page, context } = await open({ js: false })
    assert.equal(await button(page).isVisible(), false, "the button shows before the client loads")
    assert.equal(await page.locator('[tabindex="0"]').count(), 0, "a tab stop was rendered in the mark")
    await context.close()
  })

  for (const pane of [false, true]) {
    const name = pane ? "pane" : "window"
    await check(`${name}: shows only once the mark is far above the view`, async () => {
      const { page, context } = await open({ pane })
      assert.equal(await button(page).isVisible(), false, "shown at the top")
      // The mark takes no space: the first content line starts where it does.
      assert.equal(await page.evaluate(pane => {
        const mark = document.querySelector(pane ? "#pane > div" : "main > div").getBoundingClientRect()
        return mark.height === 0 && mark.width === 0 && mark.top === document.querySelector("main button").getBoundingClientRect().top
      }, pane), true, "the mark takes space")
      await scrollTo(page, pane, 300)
      await settle(page)
      assert.equal(await button(page).isVisible(), false, "shown 300px down, inside the 320px band")
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      await context.close()
    })

    await check(`${name}: the button sits above the safe area and a bottom bar, and below overlays`, async () => {
      const { page, context } = await open({ pane })
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      const gap = () => page.evaluate(() => window.innerHeight - document.getElementById("top").getBoundingClientRect().bottom)
      assert.ok(Math.abs((await gap()) - 16) < 1, "the gap to the bottom edge is " + (await gap()))
      await page.evaluate(() => document.documentElement.style.setProperty("--w-bottom-bar-space", "64px"))
      assert.ok(Math.abs((await gap()) - 80) < 1, "the bottom bar offset is not applied")
      await page.evaluate(() => document.documentElement.style.removeProperty("--w-bottom-bar-space"))
      assert.equal(await button(page).evaluate(el => getComputedStyle(el).zIndex), "50", "the stacking layer is not the sticky layer")
      await context.close()
    })

    await check(`${name}: a press scrolls to the top and moves focus to the mark`, async () => {
      const { page, context } = await open({ pane })
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      await button(page).click()
      await page.waitForFunction(pane => (pane ? document.getElementById("pane").scrollTop : window.scrollY) === 0, pane)
      assert.ok(await focusedIsMark(page), "focus is not on the mark")
      await page.keyboard.press("Tab")
      assert.equal(await page.evaluate(() => document.activeElement.textContent), "First item", "the next Tab does not reach the content after the mark")
      await settle(page)
      assert.equal(await button(page).isVisible(), false, "the button stays shown at the top")
      assert.equal(await scrollOf(page, false), 0, "the window moved")
      await context.close()
    })
  }

  await check("reduced motion: the press scrolls at once, not smoothly", async () => {
    const { page, context } = await open({ reduced: true })
    await scrollTo(page, false, 600)
    await button(page).waitFor({ state: "visible" })
    await button(page).click()
    assert.equal(await scrollOf(page, false), 0, "the scroll was not instant under reduced motion")
    await context.close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Scroll widget checks passed")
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
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}
