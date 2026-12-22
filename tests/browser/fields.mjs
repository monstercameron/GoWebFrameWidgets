// Checks Fields in Chromium: in the lines of a Repeater inside a Form and as a calculator on
// its own. One form, unique ids, Enter, errors, folds, locking, columns, axe and Arabic.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-fields-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./fields"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Fields</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(width, route = "/", options = {}) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("main h1").waitFor()
    await page.addScriptTag({ content: axeSource })
    return { context, page }
  }
  const press = (page, name) => page.getByRole("button", { name, exact: true }).click()
  const field = (scope, name) => scope.getByRole("textbox", { name: new RegExp("^" + name) })
  const line = (page, i) => page.locator("#parts [data-row]").nth(i)
  const sideways = page => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  const settled = page => page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
  const axeCheck = async page => {
    await settled(page)
    const found = await page.evaluate(async () => (await axe.run("main", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  const shoot = async (page, name) => {
    if (!process.env.SHOTS) return
    await settled(page)
    await page.screenshot({ path: join(process.env.SHOTS, "fields-" + name + ".png"), fullPage: true })
  }

  const { page } = await open(1280)
  const saved = () => page.locator("#saved").textContent()

  await check("one form on the page, and every id and reference is its own", async () => {
    await press(page, "Add row")
    await settled(page)
    const found = await page.evaluate(() => {
      const ids = [...document.querySelectorAll("main [id]")].map(e => e.id)
      const lost = [...document.querySelectorAll("main label[for], main [aria-controls]")].map(e => e.getAttribute("for") || e.getAttribute("aria-controls")).filter(id => !document.getElementById(id))
      return { forms: document.forms.length, submits: document.querySelectorAll('main button[type="submit"]').length, twice: ids.filter((id, i) => ids.indexOf(id) !== i), lost, groups: new Set([...document.querySelectorAll("main input[type=radio]")].map(r => r.name)).size }
    })
    assert.deepEqual(found, { forms: 1, submits: 1, twice: [], lost: [], groups: 3 })
    await line(page, 2).getByRole("button", { name: /Remove/ }).click()
    await page.waitForFunction(() => document.querySelectorAll("#parts [data-row]").length === 2)
  })
  await check("a label reaches the control of its own line, and a radio moves only its own group", async () => {
    await line(page, 1).locator("label", { hasText: "Amount" }).click()
    assert.ok(await field(line(page, 1), "Amount").evaluate(e => e === document.activeElement))
    await line(page, 1).getByText("Other", { exact: true }).click()
    assert.equal(await line(page, 1).getByRole("radio", { name: "Other" }).isChecked(), true)
    assert.equal(await line(page, 0).getByRole("radio", { name: "Fixed" }).isChecked(), true)
  })
  await check("Enter in a line submits the outer form once and does nothing else", async () => {
    await page.evaluate(() => { window.stayed = true })
    assert.equal(await page.locator('#parts [aria-invalid="true"]').count(), 0, "marked before the first save")
    const before = page.url()
    await field(line(page, 0), "Amount").fill("700")
    await field(line(page, 0), "Amount").press("Enter")
    await page.waitForFunction(() => document.querySelector("#saved").textContent !== "")
    assert.equal(await saved(), "1 Rent=700 =85", "one submission, with the edit in the record")
    assert.equal(await page.locator("#parts [data-row]").count(), 2)
    assert.equal(page.url(), before)
    assert.equal(await page.evaluate(() => window.stayed), true, "the page was loaded again")
  })
  await check("Checked marks the wrong fields, reads them out and opens their fold", async () => {
    const payee = field(line(page, 1), "Payee")
    await field(line(page, 1), "Note").waitFor({ state: "visible" })
    assert.equal(await payee.getAttribute("aria-invalid"), "true")
    assert.match(await payee.evaluate(e => e.getAttribute("aria-describedby").split(" ").map(id => document.getElementById(id)?.textContent ?? "").join(" ")), /This field is required/)
    assert.equal(await line(page, 1).getByRole("button", { name: "More" }).getAttribute("aria-expanded"), "true")
    assert.equal(await line(page, 0).getByRole("button", { name: "More" }).getAttribute("aria-expanded"), "false", "nothing is wrong in this one")
    assert.equal(await line(page, 0).locator('[aria-invalid="true"]').count(), 0)
    await shoot(page, "errors")
  })
  await check("a mark goes as the field is put right, and the focus stays in it", async () => {
    const payee = field(line(page, 1), "Payee")
    await payee.click()
    await page.keyboard.type("Power")
    assert.equal(await payee.inputValue(), "Power")
    assert.ok(await payee.evaluate(e => e === document.activeElement && e.getAttribute("aria-invalid") !== "true"))
    await field(line(page, 1), "Note").fill("half")
    await field(line(page, 1), "Note").press("Enter")
    await page.waitForFunction(() => document.querySelector("#saved").textContent.startsWith("2"))
    assert.equal(await saved(), "2 Rent=700 Power=85")
  })
  await check("a line keeps its fields as it moves", async () => {
    await line(page, 1).getByRole("button", { name: "Move row up" }).click()
    await settled(page)
    assert.equal(await field(line(page, 0), "Payee").inputValue(), "Power")
    assert.equal(await field(line(page, 1), "Payee").inputValue(), "Rent")
  })
  await check("a locked form locks the fields of its lines", async () => {
    await press(page, "lock")
    assert.equal(await field(line(page, 0), "Payee").isDisabled(), true)
    assert.equal(await line(page, 0).getByRole("button", { name: "More" }).isEnabled(), true, "a fold only shows and hides")
    await press(page, "lock")
    assert.equal(await field(line(page, 0), "Payee").isDisabled(), false)
  })
  await check("a calculator follows its fields, and Enter does nothing", async () => {
    const [first, second] = [page.locator("#first"), page.locator("#second")]
    await field(first, "Price").fill("2.5")
    assert.equal(await first.locator("output").textContent(), "7.5")
    assert.equal(await second.locator("output").textContent(), "6", "the other calculator is its own")
    const before = [page.url(), await saved(), await first.innerText()]
    await field(first, "Price").press("Enter")
    await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
    assert.deepEqual([page.url(), await saved(), await first.innerText()], before)
    assert.equal(await page.evaluate(() => window.stayed), true, "the page was loaded again")
  })
  await check("an unfinished number is marked and keeps the last result", async () => {
    const quantity = field(page.locator("#first"), "Quantity")
    for (const [value, message] of [["1e", /Enter a number/], ["12", /Enter 9 or less/]]) {
      await quantity.fill(value)
      assert.equal(await quantity.getAttribute("aria-invalid"), "true", value)
      assert.match(await page.locator("#first").innerText(), message)
      assert.equal(await page.locator("#second [aria-invalid='true']").count(), 0)
    }
    await quantity.fill("4")
    assert.notEqual(await quantity.getAttribute("aria-invalid"), "true")
    assert.equal(await page.locator("#first output").textContent(), "10")
  })
  await check("two columns share the width and their controls line up", async () => {
    const [a, b, box] = [await field(page.locator("#first"), "Price").boundingBox(), await field(page.locator("#first"), "Quantity").boundingBox(), await page.locator("#first").boundingBox()]
    assert.ok(Math.abs(a.y - b.y) < 1 && b.x > a.x + a.width && b.x + b.width <= box.x + box.width + 1, JSON.stringify({ a, b, box }))
  })
  for (const mode of ["light", "dark", "contrast"]) {
    await check("axe in " + mode, async () => {
      await press(page, mode)
      await axeCheck(page)
      await shoot(page, "wide-" + mode)
    })
  }
  await check("Arabic mirrors the columns", async () => {
    await press(page, "light")
    await press(page, "ar")
    await page.waitForFunction(() => document.documentElement.dir === "rtl")
    const [a, b] = [await field(page.locator("#first"), "Price").boundingBox(), await field(page.locator("#first"), "Quantity").boundingBox()]
    assert.ok(a.x > b.x + b.width, JSON.stringify({ a, b }))
    await field(page.locator("#first"), "Price").fill("")
    assert.match(await page.locator("#first").innerText(), /[\u0600-\u06ff]/, "the message is in Arabic")
    await axeCheck(page)
    await shoot(page, "wide-ar")
  })
  for (const width of [320, 375]) {
    await check(`one column at ${width}px, with no sideways scroll`, async () => {
      const { page, context } = await open(width, "/", { hasTouch: true, isMobile: true })
      const [a, b] = [await field(page.locator("#first"), "Price").boundingBox(), await field(page.locator("#first"), "Quantity").boundingBox()]
      assert.ok(b.y > a.y + a.height && Math.abs(a.x - b.x) < 1, JSON.stringify({ a, b }))
      assert.ok((await sideways(page)) <= 0)
      await axeCheck(page)
      await shoot(page, "narrow-" + width)
      await context.close()
    })
  }

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("fields: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
