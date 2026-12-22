// Checks Dialog, Drawer, AppShell and RecordList in Chromium: a drawer with a form that
// asks before it closes and keeps what was typed, its first field focused, its narrow
// edge, the side drawer opened by the app's own button, and the rules between records.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-surfaces-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./surfaces"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Surfaces</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const focused = () => page.evaluate(() => document.activeElement.id)
  const drawer = page.locator('[role="dialog"]')
  const ask = page.locator('[role="alertdialog"]')
  const asked = async () => (await page.locator("#asked").textContent()).trim()
  const axeCheck = async () => {
    const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  // The panel is at rest once its slide has finished.
  const rest = () => drawer.evaluate(el => Promise.all(el.getAnimations().map(a => a.finished)))
  const edges = () => drawer.evaluate(el => {
    const r = el.getBoundingClientRect()
    return { left: Math.round(r.left), right: Math.round(innerWidth - r.right), top: Math.round(r.top), bottom: Math.round(innerHeight - r.bottom) }
  })
  await page.addScriptTag({ content: axeSource })

  await check("a press on the backdrop closes a dialog", async () => {
    await page.locator("#plain").click()
    await drawer.waitFor()
    await page.mouse.click(20, 400)
    await drawer.waitFor({ state: "detached" })
    assert.equal(await focused(), "plain")
  })

  await check("the first field gets the focus, not the close button", async () => {
    await page.locator("#edit").click()
    await drawer.waitFor()
    assert.equal(await focused(), "name")
    await rest()
    const at = await edges()
    assert.ok(at.right === 0 && at.top === 0 && at.bottom === 0 && at.left > 0, "a wide drawer sits at the end: " + JSON.stringify(at))
    await axeCheck()
  })

  await check("an untouched form closes on Escape and the focus returns", async () => {
    await page.keyboard.press("Escape")
    await drawer.waitFor({ state: "detached" })
    assert.equal(await asked(), "escape")
    assert.equal(await focused(), "edit")
  })

  await check("Escape, the backdrop and the close button ask, and keep what was typed", async () => {
    await page.locator("#edit").click()
    await page.locator("#name").fill("Dial 7")
    const stay = async () => {
      await ask.waitFor()
      assert.equal(await page.locator("#name").inputValue(), "Dial 7")
      // Escape belongs to the question now, which ignores it.
      const before = await asked()
      await page.keyboard.press("Escape")
      assert.equal(await asked(), before, "the drawer under the question was asked too")
      await ask.getByRole("button", { name: "Stay" }).click()
      await ask.waitFor({ state: "detached" })
      // Its backdrop fades out over the drawer's own.
      await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
    }
    await page.keyboard.press("Escape")
    await stay()
    assert.equal(await focused(), "name", "the focus returns to the field")
    await page.mouse.click(20, 400)
    await stay()
    await drawer.getByRole("button", { name: "Close" }).click()
    await stay()
    assert.equal(await asked(), "escape escape outside button")
  })

  await check("Escape asks after the focus left the drawer for the page", async () => {
    await page.evaluate(() => document.activeElement.blur())
    await page.keyboard.press("Escape")
    await ask.waitFor()
    await ask.getByRole("button", { name: "Stay" }).click()
    await ask.waitFor({ state: "detached" })
    assert.equal(await asked(), "escape escape outside button escape")
  })

  await check("a menu open in the drawer takes Escape first", async () => {
    await page.locator("#unit").click()
    await page.locator('[role="menu"]').waitFor()
    await page.keyboard.press("Escape")
    await page.locator('[role="menu"]').waitFor({ state: "hidden" })
    assert.equal(await asked(), "escape escape outside button escape")
    assert.equal(await ask.count(), 0)
  })

  await check("turning the screen moves the open drawer and keeps its contents and focus", async () => {
    await page.locator("#name").focus()
    await page.locator("#name").evaluate(el => { el.dataset.same = "yes" })
    await page.setViewportSize({ width: 390, height: 800 })
    await page.locator('[role="dialog"][data-side="bottom"]').waitFor()
    await rest()
    const at = await edges()
    assert.ok(at.left === 0 && at.right === 0 && at.bottom === 0 && at.top > 0, "a narrow drawer is a bottom sheet: " + JSON.stringify(at))
    assert.equal(await page.locator("#name").inputValue(), "Dial 7")
    assert.equal(await page.locator("#name").getAttribute("data-same"), "yes")
    assert.equal(await focused(), "name")
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.locator('[role="dialog"][data-side="end"]').waitFor()
    assert.equal((await edges()).right, 0)
    await page.setViewportSize({ width: 390, height: 800 })
    await page.locator('[role="dialog"][data-side="bottom"]').waitFor()
  })

  await check("leaving closes both, and a sheet opens from the bottom", async () => {
    await page.keyboard.press("Escape")
    await ask.getByRole("button", { name: "Leave" }).click()
    await drawer.waitFor({ state: "detached" })
    await ask.waitFor({ state: "detached" })
    assert.equal(await focused(), "edit")
    // Freeze the slide at its start to see which way it comes from.
    await page.evaluate(() => {
      const animate = Element.prototype.animate
      Element.prototype.animate = function (...a) {
        const made = animate.apply(this, a)
        if (this.getAttribute("role") === "dialog") {
          made.pause()
          window.slideFrom = getComputedStyle(this).transform
          made.play()
        }
        return made
      }
    })
    await page.locator("#edit").click()
    await drawer.waitFor()
    await rest()
    const from = await page.evaluate(() => window.slideFrom)
    const [x, y] = from.replace("matrix(", "").replace(")", "").split(",").slice(4).map(Number)
    assert.ok(x === 0 && y > 0, "a bottom sheet slides up: " + from)
    await axeCheck()
    await page.keyboard.press("Escape")
    await drawer.waitFor({ state: "detached" })
  })

  await check("AppShell without its trigger: the app's button opens the side and gets the focus back", async () => {
    assert.equal(await page.locator("#shell-side-trigger").count(), 0)
    await page.locator("#more").click()
    await drawer.waitFor()
    await rest()
    await axeCheck()
    await page.keyboard.press("Escape")
    await drawer.waitFor({ state: "detached" })
    assert.equal(await focused(), "more")
  })

  await check("RecordList: a rule between rows, none after the last", async () => {
    const rules = await page.locator("#bills li").evaluateAll(rows => rows.map(li => {
      const row = getComputedStyle(li.firstElementChild)
      return [parseFloat(getComputedStyle(li).borderBlockStartWidth) > 0, row.borderBlockEndColor]
    }))
    assert.deepEqual(rules.map(r => r[0]), [false, true, true])
    for (const [, color] of rules) assert.equal(color, "rgba(0, 0, 0, 0)")
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("surfaces: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
