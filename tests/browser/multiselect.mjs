// Checks in Chromium that MultiSelect follows its container: the batch actions stand
// beside the box where there is room and below it in a 340 px drawer or a phone, whatever
// the width of the window; chips break between words only; the popup takes the edges of the
// box and leaves the actions free; the focus order is the reading order; and NoBatch.
// Set SCREENSHOTS to a folder to keep pictures of the page.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { createRequire } from "node:module"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-multiselect-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./multiselect"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>MultiSelect</title><div id="app"></div><script src="/exec.js"></script>' +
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

// measure reads the boxes of one control, and the words that a chip breaks across lines.
const measure = (page, id) => page.locator("#" + id).evaluate(input => {
  const rect = el => { const r = el.getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width } }
  const box = input.parentElement, wrap = box.parentElement
  const buttons = [...wrap.querySelectorAll("button")].filter(b => !box.contains(b) && !b.closest("[role=listbox]"))
  const broken = [], walker = document.createTreeWalker(box, NodeFilter.SHOW_TEXT)
  for (let n; (n = walker.nextNode());) for (const m of n.data.matchAll(/\S+/g)) {
    const range = document.createRange()
    range.setStart(n, m.index)
    range.setEnd(n, m.index + m[0].length)
    if (new Set([...range.getClientRects()].map(r => Math.round(r.top))).size > 1) broken.push(m[0])
  }
  return { input: rect(input), box: rect(box), wrap: rect(wrap), buttons: buttons.map(rect), broken }
})
const below = m => m.buttons.length === 2 && m.buttons.every(b => b.top >= m.box.bottom)
const beside = m => m.buttons.length === 2 && m.buttons.every(b => b.top < m.box.bottom && b.bottom > m.box.top)
const near = (a, b) => Math.abs(a - b) < 1

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(width, locale, mode, options = {}) {
    const context = await browser.newContext({ viewport: { width, height: 800 }, reducedMotion: "reduce", ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#/" + locale)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#page").waitFor()
    // On the root element the mode covers the drawer, wherever its portal lands.
    await page.evaluate(mode => { document.documentElement.dataset.theme = mode }, mode)
    return { context, page }
  }
  const shot = async (page, name) => { if (process.env.SCREENSHOTS) await page.screenshot({ path: join(process.env.SCREENSHOTS, name + ".png") }) }
  const settled = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
  // hangs asserts that the open popup has the edges of the box and starts past the control.
  async function hangs(page, id) {
    await settled(page)
    const m = await measure(page, id)
    const pop = await page.locator(`#${await page.locator("#" + id).getAttribute("aria-controls")}`).boundingBox()
    assert.ok(near(pop.x, m.box.left) && near(pop.width, m.box.width), `${id}: popup ${JSON.stringify(pop)} beside box ${JSON.stringify(m.box)}`)
    const gap = pop.y >= m.box.bottom ? pop.y - m.wrap.bottom : m.wrap.top - pop.y - pop.height
    assert.ok(gap >= 0 && gap < 12, `${id}: the popup is ${gap}px from the control`)
  }

  for (const width of [360, 1280]) for (const [locale, mode] of [["en", "light"], ["en", "dark"], ["en", "contrast"], ["es", "light"], ["ar", "light"]]) {
    await check(`${width}px ${locale} ${mode}: a drawer has the actions below the box`, async () => {
      const { page, context } = await open(width, locale, mode, width < 768 ? { hasTouch: true, isMobile: true } : {})
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "the page scrolls sideways")
      const inPage = await measure(page, "page")
      assert.ok(width < 768 ? below(inPage) : beside(inPage), `actions of the page's field: ${JSON.stringify(inPage)}`)
      assert.equal((await measure(page, "bare")).buttons.length, 0, "NoBatch still draws actions")
      if (width === 1280) assert.ok((await measure(page, "row")).box.width > 200, "a parent that fits its content collapses the field")
      await page.getByRole("button", { name: "Open drawer" }).click()
      await page.locator("#drawer").waitFor()
      await settled(page)
      const m = await measure(page, "drawer")
      assert.ok(m.wrap.width < 340, `the drawer's field is ${m.wrap.width}px wide`)
      assert.ok(below(m), `actions of the drawer's field: ${JSON.stringify(m)}`)
      assert.ok(near(m.box.width, m.wrap.width), `the box takes ${m.box.width} of ${m.wrap.width}px`)
      assert.deepEqual(m.broken, [], "words broken in a chip")
      await shot(page, `drawer-${width}-${locale}-${mode}`)
      await page.locator("#drawer").press("ArrowDown")
      await page.locator("#drawer[aria-expanded=true]").waitFor()
      await hangs(page, "drawer")
      await shot(page, `drawer-open-${width}-${locale}-${mode}`)
      await page.addScriptTag({ content: axeSource }).catch(() => page.evaluate(axeSource))
      const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
      assert.deepEqual(found, [], "axe violations")
      await context.close()
    })
  }

  const { page, context } = await open(1280, "en", "light")
  await check("the actions follow the container and chips keep their words", async () => {
    for (const [width, where] of [[640, beside], [480, beside], [380, below], [340, below], [260, below], [200, below]]) {
      await page.locator("#host").evaluate((el, w) => { el.style.width = w + "px" }, width)
      const m = await measure(page, "page")
      assert.ok(where(m), `${width}px: ${JSON.stringify(m)}`)
      assert.deepEqual(m.broken, [], `${width}px: broken words`)
    }
  })
  await check("only a word wider than the box breaks, and the popup follows a growing box", async () => {
    await page.locator("#host").evaluate(el => { el.style.width = "240px" })
    const field = page.locator("#page")
    await field.press("ArrowDown")
    for (const name of ["Everyday Checking", "Emergency Savings", "Supercalifragilisticexpialidociousaccount"]) {
      await page.locator("#host").getByRole("option", { name }).click()
      await hangs(page, "page")
    }
    const m = await measure(page, "page")
    assert.deepEqual(m.broken, ["Supercalifragilisticexpialidociousaccount"])
    assert.ok(await page.locator("#host").evaluate(el => el.scrollWidth <= el.clientWidth), "the chip leaves the box")
    await shot(page, "narrow-many")
    await field.press("Escape")
  })
  await check("Select visible can be pressed while the list is open below it", async () => {
    await page.locator("#host").evaluate(el => { el.style.width = "300px" })
    const host = page.locator("#host")
    await host.getByRole("button", { name: "Clear all" }).click()
    await page.locator("#page").click()
    await page.locator("#page").pressSequentially("check")
    await hangs(page, "page")
    await host.getByRole("button", { name: "Select visible" }).click()
    assert.deepEqual(await host.getByRole("button", { name: /^Remove / }).evaluateAll(all => all.map(el => el.getAttribute("aria-label"))), ["Remove Bills Checking", "Remove Everyday Checking"])
  })
  await check("the focus order is chips, field, Select visible, Clear all", async () => {
    await page.getByRole("button", { name: "Open drawer" }).click()
    const drawer = page.getByRole("dialog")
    await drawer.getByRole("button", { name: "Remove Bills Checking" }).focus()
    const seen = []
    for (let i = 0; i < 4; i++) {
      seen.push(await page.evaluate(() => { const el = document.activeElement, r = el.getBoundingClientRect(); return [el.getAttribute("aria-label") || el.id || "", Math.round(r.top + r.height / 2), el.textContent] }))
      await page.keyboard.press("Tab")
    }
    assert.deepEqual([seen[0][0], seen[1][0], seen[2][2], seen[3][2]], ["Remove Bills Checking", "drawer", "Select visible", "Clear all"])
    assert.ok(seen[2][1] > seen[1][1] && seen[2][1] === seen[3][1], `focus jumps: ${JSON.stringify(seen)}`)
  })
  await context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("MultiSelect checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
