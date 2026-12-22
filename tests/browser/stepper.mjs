// Checks Stepper in Chromium: that Step.Done marks steps, opens the next one in a linear
// stepper and closes it again, that Compact shows one line on a narrow container and the list
// on a wide one, that the line opens a list that says which step is current and which are
// completed, that picking a step closes it and puts the focus on the line, and that every form
// passes axe and fits the page, in Arabic too. SHOTS=<dir> also saves pictures there.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-stepper-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./stepper"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const html = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Stepper</title><div id="app"></div><script src="/exec.js"></script>' +
    '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html; charset=utf-8", html]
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
  async function open(width, route, change = "") {
    const context = await browser.newContext({ viewport: { width, height: 800 }, reducedMotion: "reduce", hasTouch: width < 768, isMobile: width < 768 })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#s").waitFor()
    if (change) await page.locator("#" + change).click()
    if (change === "arabic") await page.waitForFunction(() => document.documentElement.dir === "rtl")
    return page
  }
  const line = page => page.locator("#s-line")
  const list = page => page.locator("#s ol")
  const step = (page, i) => page.locator("#s-" + i)
  const focused = page => page.evaluate(() => document.activeElement.id)
  const snapshot = page => page.locator("#s").ariaSnapshot()
  const fits = async page => assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "the page scrolls sideways")
  const axeCheck = async page => {
    await page.addScriptTag({ content: axeSource })
    const found = await page.evaluate(async () => (await axe.run("#s", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, name + ".png") }) }

  const wide = await open(1280, "/")
  await check("Done marks the steps and names them completed", async () => {
    const tree = await snapshot(wide)
    assert.match(tree, /button "Household completed"/)
    assert.match(tree, /button "Accounts and cards completed"/)
    assert.match(tree, /button "Regular bills"/)
    assert.equal(await step(wide, 1).getAttribute("aria-current"), "step")
    assert.deepEqual(await wide.locator("#s ol [data-state]").allTextContents(), ["\u2713", "\u2713", "3", "4", "5"])
    assert.equal(await step(wide, 3).getAttribute("aria-disabled"), "true")
  })
  await check("a linear stepper opens and closes the next step as Done changes", async () => {
    await wide.getByRole("checkbox", { name: "Done 3" }).click()
    assert.equal(await step(wide, 4).getAttribute("aria-disabled"), null, "the optional step 4 does not hold step 5 back")
    await wide.getByRole("checkbox", { name: "Done 1" }).click()
    assert.equal(await step(wide, 2).getAttribute("aria-disabled"), "true")
    assert.equal(await step(wide, 1).getAttribute("aria-disabled"), null, "the open step is not locked")
    await wide.getByRole("textbox", { name: "Accounts and cards" }).waitFor()
    assert.doesNotMatch(await snapshot(wide), /Household completed/)
  })
  await check("without Compact there is no line", async () => assert.equal(await line(wide).count(), 0))
  await check("the list passes axe", async () => axeCheck(wide))
  await wide.context().close()

  for (const [width, route, narrow] of [[1280, "/narrow", false], [1280, "/column", true], [375, "/narrow", true], [320, "/narrow", true], [1280, "/always", true]]) {
    await check(`${route} at ${width}px shows ${narrow ? "the line" : "the list"}`, async () => {
      const page = await open(width, route)
      assert.equal(await line(page).isVisible(), narrow)
      assert.equal(await list(page).isVisible(), !narrow)
      if (!narrow) assert.equal(await list(page).evaluate(el => getComputedStyle(el).flexDirection), "row")
      await fits(page)
      await axeCheck(page)
      await page.context().close()
    })
  }

  const phone = await open(375, "/narrow")
  await check("the line names the step and the number completed on a touch target", async () => {
    assert.match(await snapshot(phone), /button "Step 2 of 5: Accounts and cards 2 of 5 completed"/)
    const box = await line(phone).boundingBox()
    assert.ok(box.height >= 44 && box.height < 60, `the line is ${box.height}px high`)
  })
  await check("the panel keeps its name while the list is hidden", async () => {
    await phone.getByRole("group", { name: "Accounts and cards completed", exact: true }).waitFor()
  })
  await check("the line opens the list, which says what is current and completed", async () => {
    await line(phone).focus()
    await phone.keyboard.press("Enter")
    assert.equal(await line(phone).getAttribute("aria-expanded"), "true")
    await phone.getByRole("list", { name: "Setup steps" }).waitFor()
    assert.match(await snapshot(phone), /button "Household completed"/)
    assert.equal(await phone.locator('#s ol [aria-current="step"]').getAttribute("id"), "s-1")
    await axeCheck(phone)
    await fits(phone)
  })
  await check("a locked step does nothing", async () => {
    await step(phone, 4).click({ force: true })
    assert.equal(await list(phone).isVisible(), true)
    assert.equal(await step(phone, 1).getAttribute("aria-current"), "step")
  })
  await check("picking a step with the keyboard closes the list and focuses the line", async () => {
    await line(phone).focus()
    await phone.keyboard.press("Tab")
    assert.equal(await focused(phone), "s-0")
    await phone.keyboard.press("Enter")
    assert.equal(await list(phone).isVisible(), false)
    assert.equal(await focused(phone), "s-line")
    assert.match(await line(phone).textContent(), /Step 1 of 5: Household/)
  })
  await check("Continue moves on and closes an open list", async () => {
    await line(phone).click()
    await phone.getByRole("button", { name: "Continue" }).click()
    assert.equal(await list(phone).isVisible(), false)
    assert.match(await line(phone).textContent(), /Step 2 of 5/)
  })
  await phone.context().close()

  for (const [width, route, change] of [[375, "/narrow", ""], [375, "/narrow", "dark"], [375, "/narrow", "contrast"], [375, "/narrow", "arabic"], [1280, "/narrow", ""], [1280, "/always", "dark"], [1280, "/always", "contrast"], [1280, "/always", "arabic"]]) {
    await check(`${route} ${change || "light"} at ${width}px passes axe open and closed`, async () => {
      const page = await open(width, route, change)
      const name = [route.slice(1), width, change || "light"].join("-")
      if (change === "arabic" && await line(page).isVisible()) assert.match(await line(page).textContent(), /الخطوة 2 من 5: الحسابات والبطاقات/)
      await axeCheck(page)
      await shot(page, name)
      if (await line(page).isVisible()) {
        await line(page).click()
        await axeCheck(page)
        await fits(page)
        await shot(page, name + "-open")
      }
      await page.context().close()
    })
  }

  assert.deepEqual(errors, [], "browser errors")
  console.log("Stepper checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
