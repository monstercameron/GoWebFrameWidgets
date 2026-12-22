// Checks Conversation in Chromium: in the page layout, that the page scrolls and not a box,
// that the conversation fills the screen, that the composer sits at the bottom edge above a
// BottomBar and above the on-screen keyboard, and that following and "Latest" move the page
// or the pane; in both layouts, that Stop is there only while something runs, that Enter
// follows the pointer, that a refused message keeps the draft, and that every message is
// named and reports its actions.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-conversation-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./conversation"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Conversation</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(route, width, height, touch = false) {
    const context = await browser.newContext({ viewport: { width, height }, hasTouch: touch, isMobile: touch })
    await context.route(/.*/, r => r.request().url().startsWith(origin) ? r.continue() : r.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    // Chromium has no on-screen keyboard to open, so the visual viewport it would shrink is played.
    await page.addInitScript(() => {
      const view = new EventTarget()
      Object.assign(view, { covered: 0, offsetTop: 0, scale: 1 })
      Object.defineProperty(view, "height", { get: () => window.innerHeight - view.covered })
      Object.defineProperty(window, "visualViewport", { value: view })
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#draft").waitFor()
    await settle(page)
    return { context, page }
  }
  const settle = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 60)))))
  const fire = async (page, name) => { await page.evaluate(n => window.dispatchEvent(new Event(n)), name); await settle(page) }
  const box = locator => locator.boundingBox()
  const bottom = async locator => { const b = await box(locator); return b.y + b.height }
  const state = page => page.locator("#state").textContent()
  const stop = page => page.getByRole("button", { name: "Stop response" })
  const latest = page => page.getByRole("button", { name: "Go to latest message" })
  const dock = page => page.locator("form").locator("xpath=..")
  const scrollY = page => page.evaluate(() => window.scrollY)
  const focusedID = page => page.evaluate(() => document.activeElement.id || document.activeElement.getAttribute("role") || document.activeElement.tagName)
  // The end of the last message is in view, above the composer.
  const atLatest = async page => {
    const end = await bottom(page.locator("article").last()), top = (await box(dock(page))).y
    assert.ok(end <= top + 1 && end > top - 60, `the last message ends at ${end}, the composer starts at ${top}`)
  }
  const near = (got, want, what) => assert.ok(Math.abs(got - want) <= 1, `${what}: got ${got}, want ${want}`)
  const axeCheck = async page => {
    await page.evaluate(() => Promise.all(document.getAnimations().map(a => a.finished.catch(() => {}))))
    const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }

  const phone = await open("/", 360, 640, true)
  const p = phone.page
  const nav = p.locator("#bottom")
  await check("the page scrolls, not a box, and never sideways", async () => {
    const log = await p.getByRole("log").evaluate(el => ({ inner: el.scrollHeight - el.clientHeight, overflow: getComputedStyle(el).overflowY }))
    assert.deepEqual(log, { inner: 0, overflow: "visible" })
    assert.ok(await p.evaluate(() => document.documentElement.scrollHeight > 2 * window.innerHeight))
    assert.equal(await p.evaluate(() => document.documentElement.scrollWidth), 360)
  })
  await check("it opens at the latest message, with the composer on the BottomBar", async () => {
    await atLatest(p)
    near(await bottom(dock(p)), (await box(nav)).y, "the composer ends on the bar")
    assert.equal(await latest(p).count(), 0, "Latest is hidden at the end")
  })
  await check("scrolling up stops following, and the composer stays at the bottom edge", async () => {
    await p.evaluate(() => window.scrollBy(0, -500))
    await latest(p).waitFor()
    const at = await scrollY(p)
    await fire(p, "fixture-stream")
    assert.equal(await scrollY(p), at, "new output moved the reader")
    near(await bottom(dock(p)), (await box(nav)).y, "the composer ends on the bar")
    const float = await box(latest(p))
    assert.ok(float.y + float.height <= (await box(dock(p))).y, "Latest is over the composer")
  })
  await check("Latest goes to the end and follows from there", async () => {
    await latest(p).click()
    await settle(p)
    await atLatest(p)
    await latest(p).waitFor({ state: "hidden" })
    await fire(p, "fixture-stream")
    await atLatest(p)
  })
  await check("the composer rises above the keyboard and the last message with it", async () => {
    await p.evaluate(() => { visualViewport.covered = 280; visualViewport.dispatchEvent(new Event("resize")) })
    await settle(p)
    near(await bottom(dock(p)), 360, "the composer ends on the keyboard")
    await atLatest(p)
    await p.evaluate(() => { visualViewport.offsetTop = 100; visualViewport.dispatchEvent(new Event("scroll")) })
    await settle(p)
    near(await bottom(dock(p)), 460, "the composer follows a page the browser pushed up")
    await p.evaluate(() => { Object.assign(visualViewport, { covered: 0, offsetTop: 0 }); visualViewport.dispatchEvent(new Event("resize")) })
    await settle(p)
    near(await bottom(dock(p)), (await box(nav)).y, "the composer is back on the bar")
    await atLatest(p)
  })
  await check("zooming in is not taken for a keyboard", async () => {
    await p.evaluate(() => { Object.assign(visualViewport, { covered: 320, scale: 2 }); visualViewport.dispatchEvent(new Event("resize")) })
    await settle(p)
    near(await bottom(dock(p)), (await box(nav)).y, "the composer stays on the bar")
    await p.evaluate(() => { Object.assign(visualViewport, { covered: 0, scale: 1 }); visualViewport.dispatchEvent(new Event("resize")) })
  })
  await check("Enter makes a new line on a touch screen, and the field grows with it", async () => {
    const field = p.locator("#draft")
    assert.equal(await field.getAttribute("enterkeyhint"), "enter")
    await fire(p, "fixture-done")
    const before = (await box(field)).height
    await field.fill("first line")
    await field.press("Enter")
    await field.pressSequentially("second line")
    assert.equal(await field.inputValue(), "first line\nsecond line")
    assert.equal(await state(p), "", "Enter sent the message")
    await settle(p)
    assert.ok((await box(field)).height > before, "the field did not grow")
    await field.fill("a\n".repeat(30))
    await settle(p)
    assert.ok((await box(dock(p))).height < 180, "a long draft takes the whole screen")
    await atLatest(p)
    await field.fill("on a phone")
    await p.getByRole("button", { name: "Send message" }).click()
    await settle(p)
    assert.equal(await state(p), "submit:on a phone:true")
    await atLatest(p)
  })
  await check("a touch screen keeps the keyboard closed when Stop leaves", async () => {
    await fire(p, "fixture-stream")
    await stop(p).focus()
    await fire(p, "fixture-done")
    assert.equal(await focusedID(p), "log")
  })
  await phone.context.close()

  const short = await open("/short", 390, 1000, true)
  await check("a short conversation fills the screen without scrolling it", async () => {
    near(await bottom(dock(short.page)), (await box(short.page.locator("#bottom"))).y, "the composer ends on the bar")
    assert.equal(await short.page.evaluate(() => document.documentElement.scrollHeight - window.innerHeight), 0, "the page scrolls by")
    assert.equal(await latest(short.page).count(), 0)
  })
  await short.context.close()

  const desk = await open("/plain", 1280, 720)
  const d = desk.page
  await d.addScriptTag({ content: axeSource })
  await check("without a BottomBar the composer is on the bottom edge", async () => {
    near(await bottom(dock(d)), 720, "the composer ends at")
    await atLatest(d)
  })
  await check("a control that takes the focus is not left under the composer", async () => {
    await d.evaluate(() => window.scrollTo(0, 0))
    await settle(d)
    const buttons = d.getByRole("button", { name: /^(Copy|Ask again|More actions)$/ })
    await buttons.first().focus()
    for (let i = 1; i < 15; i++) {
      await d.keyboard.press("Tab")
      const focused = await d.evaluate(() => { const r = document.activeElement.getBoundingClientRect(); return { bottom: r.bottom, top: r.top } })
      const top = (await box(dock(d))).y
      assert.ok(focused.bottom <= top && focused.top >= 0, `tab ${i}: the button ends at ${focused.bottom}, the composer starts at ${top}`)
    }
  })
  await check("Latest hands its focus to the field", async () => {
    await d.evaluate(() => window.scrollTo(0, 0))
    await latest(d).waitFor()
    await latest(d).focus()
    await d.keyboard.press("Enter")
    await settle(d)
    assert.equal(await focusedID(d), "draft")
    await atLatest(d)
  })
  await check("Enter sends with a mouse, Shift+Enter does not, and a refused or blank draft stays", async () => {
    const field = d.locator("#draft")
    assert.equal(await field.getAttribute("enterkeyhint"), "send")
    await field.fill("   ")
    await field.press("Enter")
    assert.equal(await state(d), "", "a blank draft was sent")
    await field.fill("no thanks")
    await field.press("Shift+Enter")
    assert.equal(await field.inputValue(), "no thanks\n")
    await field.press("Enter")
    assert.equal(await state(d), "submit:no thanks\n:false")
    assert.equal(await field.inputValue(), "no thanks\n", "a refused message left the draft")
    await field.fill("yes")
    await field.press("Enter")
    assert.equal(await state(d), "submit:yes:true")
    assert.equal(await field.inputValue(), "")
    await settle(d)
    await atLatest(d)
  })
  await check("each message is an article named by its author", async () => {
    assert.equal(await d.getByRole("article", { name: "You", exact: true }).count(), 9)
    assert.equal(await d.getByRole("article", { name: "Assistant", exact: true }).count(), 8)
  })
  await check("a message reports its buttons and its menu", async () => {
    const answer = d.locator('[data-message-id="a7"]')
    await answer.getByRole("button", { name: "Ask again" }).click()
    assert.equal(await state(d), "a7:again")
    await answer.getByRole("button", { name: "More actions" }).click()
    await d.getByRole("menuitem", { name: "Report a problem" }).click()
    assert.equal(await state(d), "a7:report")
    await d.getByRole("menu").waitFor({ state: "detached" })
  })
  for (const theme of ["light", "dark", "contrast"]) {
    await check("axe finds nothing in the " + theme + " mode", async () => {
      await d.locator("#theme").evaluate((el, v) => { el.dataset.theme = v }, theme)
      await settle(d)
      await axeCheck(d)
    })
  }
  await desk.context.close()

  const pane = await open("/pane", 800, 700)
  const q = pane.page
  await check("in a pane the pane scrolls and follows, and the page stays", async () => {
    const el = q.locator("#pane")
    assert.ok(await el.evaluate(e => e.scrollHeight > 2 * e.clientHeight))
    near(await bottom(dock(q)), await bottom(el), "the composer ends with the pane")
    await atLatest(q)
    await el.evaluate(e => { e.scrollTop -= 300 })
    await latest(q).waitFor()
    await latest(q).click()
    await settle(q)
    await atLatest(q)
    assert.equal(await scrollY(q), 0)
  })
  await pane.context.close()

  const linked = await open("/panel", 800, 700)
  await check("a page opened by a link in the app is at the latest message and follows", async () => {
    await linked.page.evaluate(() => { location.hash = "/plain" })
    await linked.page.locator('[data-conversation="page"]').first().waitFor()
    await settle(linked.page)
    await atLatest(linked.page)
    assert.equal(await latest(linked.page).count(), 0)
    await fire(linked.page, "fixture-stream")
    await atLatest(linked.page)
    await linked.page.evaluate(() => window.scrollTo(0, 0))
    await latest(linked.page).waitFor()
  })
  await linked.context.close()

  const split = await open("/split", 1000, 700)
  await check("it follows the page when the pane around it stops scrolling, and back", async () => {
    const s = split.page
    await atLatest(s)
    await s.setViewportSize({ width: 500, height: 700 })
    await settle(s)
    await atLatest(s)
    await s.evaluate(() => window.scrollBy(0, -500))
    await latest(s).waitFor()
    await latest(s).click()
    await settle(s)
    await atLatest(s)
    await s.setViewportSize({ width: 1000, height: 700 })
    await settle(s)
    await atLatest(s)
    near(await bottom(dock(s)), await bottom(s.locator("#pane")), "the composer ends with the pane")
    await s.locator("#pane").evaluate(e => { e.scrollTop -= 300 })
    await latest(s).waitFor()
  })
  await split.context.close()

  const panel = await open("/panel", 1280, 720)
  const l = panel.page
  await l.addScriptTag({ content: axeSource })
  await check("in a panel the messages scroll in their box and hold the focus", async () => {
    const log = l.getByRole("log")
    assert.ok(await log.evaluate(el => el.scrollHeight - el.clientHeight - el.scrollTop <= 1 && el.scrollTop > 0))
    await log.focus()
    await l.keyboard.press("PageUp")
    await latest(l).waitFor()
  })
  await check("Stop is there only while something runs, after Send, and hands its focus on", async () => {
    assert.equal(await stop(l).count(), 0)
    const send = l.getByRole("button", { name: "Send message" })
    const at = await box(send)
    await fire(l, "fixture-stream")
    await stop(l).waitFor()
    const now = await box(send) // it may still pulse as it turns busy, which moves its edges but not its centre
    near(now.x + now.width / 2, at.x + at.width / 2, "Send moved sideways when Stop came")
    near(now.y + now.height / 2, at.y + at.height / 2, "Send moved when Stop came")
    await axeCheck(l)
    await stop(l).focus()
    await l.keyboard.press("Enter")
    await settle(l)
    assert.equal(await state(l), "stopped")
    assert.equal(await stop(l).count(), 0)
    assert.equal(await focusedID(l), "draft")
  })
  await check("a button of a message keeps the focus while the message streams", async () => {
    const copy = l.locator('[data-message-id="a7"]').getByRole("button", { name: "Copy" })
    await copy.focus()
    await fire(l, "fixture-stream")
    assert.ok(await copy.evaluate(el => el === document.activeElement))
  })
  await panel.context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("Conversation checks passed")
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
