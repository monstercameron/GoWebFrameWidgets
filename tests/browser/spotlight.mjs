// Checks the Spotlight in Chromium: the scroll, the ring in each colour mode and in forced
// colours, the note as a status region that is announced again on each Point, focus that
// stays put, the clearing rules, the first control in the document, reduced motion, and a
// phone where the note does not cover the control. Nothing leaves the machine.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-spotlight-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./spotlight"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Spotlight</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
  res.end(body)
})
// Every connection the browser makes goes through this proxy, which refuses it, so the
// test makes no request beyond its own server.
const proxy = createServer((req, res) => { res.writeHead(502); res.end() })
proxy.on("connect", (req, socket) => socket.end("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
const browser = await (async () => {
  proxy.listen(0, "127.0.0.1")
  await once(proxy, "listening")
  return chromium.launch({ executablePath: process.env.CHROMIUM_PATH, proxy: { server: "http://127.0.0.1:" + proxy.address().port, bypass: "127.0.0.1" } })
})()
const errors = []
const expected = /found no control with Target/

async function check(name, run) {
  try {
    await run()
  } catch (e) {
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}

// open loads the fixture in a context of its own. mode is the colour mode the visitor
// picked, forced turns on forced colours and reduced turns on reduced motion.
async function open(width, { mode = "light", forced = false, reduced = false, height = 800 } = {}) {
  const context = await browser.newContext({ viewport: { width, height }, forcedColors: forced ? "active" : "none", reducedMotion: reduced ? "reduce" : "no-preference" })
  await context.addInitScript(m => localStorage.setItem("gwfw.mode", m), mode)
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error/.test(msg.text())) errors.push(msg.text())
    else if (/gowebframewidgets:/.test(msg.text()) && !expected.test(msg.text())) errors.push(msg.text())
  })
  await page.goto("http://127.0.0.1:" + server.address().port + "/#/")
  await page.waitForFunction(() => window.__FW_WASM_READY__).catch(e => { throw new Error(["the page did not start", ...errors].join("\n"), { cause: e }) })
  await page.locator("#export-button").waitFor()
  return { context, page }
}

// point presses a Point control and waits for the scroll to settle.
async function point(page, id) {
  await page.locator("#" + id).click()
  await page.waitForTimeout(600)
}

const noteText = page => page.locator('[role="status"]').innerText()
const ringed = page => page.evaluate(() => [...document.querySelectorAll('[data-spot-ring="on"]')].map(el => el.id))
const inView = (page, id) => page.evaluate(id => {
  const r = document.getElementById(id).getBoundingClientRect()
  return r.top >= 0 && r.bottom <= window.innerHeight
}, id)

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")

  const wide = await open(1280)
  const page = wide.page
  await check("the status region exists, empty, before any Point", async () => {
    const status = page.locator('[role="status"]')
    assert.equal(await status.count(), 1)
    assert.equal(await status.getAttribute("aria-live"), "polite")
    assert.equal(await status.evaluate(el => el.childElementCount), 0)
    assert.deepEqual(await ringed(page), [])
  })
  await check("Point scrolls to the control, rings it and shows the note, and focus stays on the button", async () => {
    await page.locator("#point-export").focus()
    assert.equal(await inView(page, "export-button"), false, "the control starts in view")
    await point(page, "point-export")
    assert.equal(await inView(page, "export-button"), true, "the control is not in view after Point")
    assert.deepEqual(await ringed(page), ["export-button"])
    assert.equal(await noteText(page), "Export is here")
    assert.equal(await page.evaluate(() => document.activeElement.id), "point-export", "focus moved")
    assert.equal(await page.locator("#current").innerText(), "export")
  })
  await check("the ring is an outline that does not move the layout", async () => {
    const before = await page.evaluate(() => { const r = document.getElementById("clear").getBoundingClientRect(); return r.top + scrollY })
    assert.equal(await page.evaluate(() => getComputedStyle(document.getElementById("clear")).outlineStyle), "none", "an unringed control has an outline")
    await point(page, "point-export")
    const style = await page.evaluate(() => { const s = getComputedStyle(document.getElementById("export-button")); return { style: s.outlineStyle, width: s.outlineWidth, color: s.outlineColor } })
    assert.equal(style.style, "solid")
    assert.notEqual(style.width, "0px")
    const after = await page.evaluate(() => { const r = document.getElementById("clear").getBoundingClientRect(); return r.top + scrollY })
    assert.ok(Math.abs(after - before) < 1, `the sibling moved from ${before} to ${after}`)
  })
  await check("pressing the pointed control clears the ring and the note", async () => {
    await page.locator("#export-button").click()
    assert.equal(await noteText(page), "")
    assert.deepEqual(await ringed(page), [])
    assert.equal(await page.locator("#current").innerText(), "")
  })
  await check("the pointed control still does its own work when pressed", async () => {
    assert.equal(await page.locator("#exported").innerText(), "yes")
  })
  await check("Clear takes both down", async () => {
    await point(page, "point-export")
    await page.locator("#clear").click()
    assert.equal(await noteText(page), "")
    assert.deepEqual(await ringed(page), [])
  })
  await check("Close takes both down", async () => {
    await point(page, "point-export")
    await page.getByRole("button", { name: "Close", exact: true }).click()
    assert.equal(await noteText(page), "")
    assert.deepEqual(await ringed(page), [])
  })
  await check("Escape does not clear, and the page keeps its controls", async () => {
    await point(page, "point-export")
    await page.keyboard.press("Escape")
    assert.equal(await noteText(page), "Export is here")
    assert.deepEqual(await ringed(page), ["export-button"])
    await page.locator("#clear").click()
  })
  await check("the same control announces again: the note is a new node each time", async () => {
    await point(page, "point-export")
    const first = await page.locator('[role="status"] > *').elementHandle()
    await point(page, "point-again")
    const second = await page.locator('[role="status"] > *').elementHandle()
    assert.equal(await noteText(page), "Export is here")
    assert.equal(await first.evaluate((el, other) => el === other, second), false, "the note was not replaced")
    await page.locator("#clear").click()
  })
  await check("a missing ID rings nothing, shows the note and warns", async () => {
    const warned = page.waitForEvent("console", m => /found no control with Target/.test(m.text()))
    await page.locator("#point-missing").click()
    assert.match((await warned).text(), /gowebframewidgets: widgets\.Spotlight: Point/)
    assert.equal(await noteText(page), "Nothing to see")
    assert.deepEqual(await ringed(page), [])
    await page.locator("#clear").click()
  })
  await check("the first control with the ID in the document is used, even when mounted last", async () => {
    await point(page, "point-dup")
    assert.deepEqual(await ringed(page), ["dup-bottom-button"])
    await page.locator("#add-top").click()
    await page.locator("#dup-top-button").waitFor()
    await point(page, "point-dup")
    assert.deepEqual(await ringed(page), ["dup-top-button"])
    assert.equal(await inView(page, "dup-top-button"), true)
    await page.locator("#clear").click()
  })
  await check("reduced motion scrolls at once", async () => {
    const still = await open(1280, { reduced: true })
    await still.page.locator("#point-export").click()
    assert.equal(await inView(still.page, "export-button"), true, "the scroll was not instant")
    await still.context.close()
  })
  await check("the rings are outlines in dark, contrast and forced colours", async () => {
    for (const options of [{ mode: "dark" }, { mode: "contrast" }, { mode: "light", forced: true }]) {
      const other = await open(1280, options)
      await other.page.locator("#point-export").click()
      const outline = await other.page.evaluate(() => getComputedStyle(document.getElementById("export-button")).outlineStyle)
      assert.equal(outline, "solid", JSON.stringify(options))
      await other.context.close()
    }
  })
  await check("a route change clears the ring and the note", async () => {
    await point(page, "point-export")
    await page.locator("#go-other").click()
    await page.locator("h1", { hasText: "Other page" }).waitFor()
    assert.equal(await noteText(page), "")
    assert.deepEqual(await ringed(page), [])
    await page.locator("#go-home").click()
    await page.locator("#export-button").waitFor()
    assert.deepEqual(await ringed(page), [])
  })
  await wide.context.close()

  const phone = await open(390)
  await check("on a phone the note does not cover the control", async () => {
    await point(phone.page, "point-export")
    const boxes = await phone.page.evaluate(() => {
      const box = el => { const r = el.getBoundingClientRect(); return { top: r.top, bottom: r.bottom, left: r.left, right: r.right } }
      return { control: box(document.getElementById("export-button")), note: box(document.querySelector('[role="status"]').parentElement) }
    })
    const overlap = boxes.control.top < boxes.note.bottom && boxes.note.top < boxes.control.bottom && boxes.control.left < boxes.note.right && boxes.note.left < boxes.control.right
    assert.equal(overlap, false, JSON.stringify(boxes))
    assert.ok(await phone.page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "the page scrolls sideways")
    const hit = await phone.page.evaluate(() => { const r = document.getElementById("export-button").getBoundingClientRect(); const el = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2); return !!el && !!document.getElementById("export-button").contains(el) })
    assert.equal(hit, true, "something covers the control")
  })
  await phone.context.close()

  const unexpected = errors.filter(e => !expected.test(e))
  assert.deepEqual(unexpected, [], "browser errors")
  console.log("Spotlight checks passed")
} finally {
  server.closeAllConnections()
  proxy.closeAllConnections()
  server.close()
  proxy.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
