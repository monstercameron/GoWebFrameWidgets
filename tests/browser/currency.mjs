// Checks CurrencyField with Evaluate in Chromium: a sum is not an error while it is
// typed, its preview is drawn at once and announced once typing pauses, Enter and blur
// replace the sum with its answer and fire OnInput then OnChange, and Enter submits the
// form with the answer in the field's value.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-currency-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./currency"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Currency</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[req.url] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type })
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
  async function open() {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    // Records each submit of the form and stops the navigation, so the test reads what was sent.
    await page.evaluate(() => {
      window.__submits = []
      document.addEventListener("submit", e => {
        e.preventDefault()
        window.__submits.push(new FormData(e.target).get("amount"))
      }, true)
    })
    return { context, page }
  }
  const text = (page, id) => page.locator("#" + id).textContent()
  const log = page => page.locator("#log").textContent()

  await check("typing a sum is not an error and previews its answer", async () => {
    const { context, page } = await open()
    const field = page.locator("#amount")
    await field.fill("")
    await field.click()
    await page.keyboard.type("12+8.50")
    assert.equal(await field.getAttribute("aria-invalid"), "false")
    assert.equal(await field.getAttribute("inputmode"), "text")
    assert.equal(await text(page, "amount-prev"), "= 20.50")
    assert.match(await field.getAttribute("aria-describedby"), /amount-prev/)
    // The leading "12" is a plain amount, so it commits as it always has; the sum does not.
    assert.equal(await text(page, "minor"), "1200", "typing must not commit the sum")
    await context.close()
  })

  await check("the spoken preview waits for typing to pause", async () => {
    const { context, page } = await open()
    await page.evaluate(() => {
      window.__spoken = []
      const live = document.querySelector('span[aria-live="polite"]')
      new MutationObserver(() => window.__spoken.push(live.textContent)).observe(live, { childList: true, characterData: true, subtree: true })
    })
    await page.locator("#amount").fill("")
    await page.locator("#amount").click()
    await page.keyboard.type("1+2.5", { delay: 60 })
    await page.waitForFunction(() => document.querySelector('span[aria-live="polite"]').textContent === "= 3.50")
    assert.deepEqual(await page.evaluate(() => window.__spoken.filter(Boolean)), ["= 3.50"])
    await context.close()
  })

  await check("an unfinished sum is an error only after blur", async () => {
    const { context, page } = await open()
    const field = page.locator("#amount")
    await field.fill("")
    await field.click()
    await page.keyboard.type("12+")
    assert.equal(await field.getAttribute("aria-invalid"), "false", "the error shows while the sum is typed")
    assert.equal(await text(page, "amount-prev"), "")
    await page.locator("#elsewhere").click()
    assert.equal(await field.getAttribute("aria-invalid"), "true")
    assert.equal(await field.inputValue(), "12+")
    await context.close()
  })

  await check("Enter replaces the sum, fires OnInput then OnChange, and submits the answer", async () => {
    const { context, page } = await open()
    const field = page.locator("#amount")
    await field.fill("")
    await field.click()
    await page.keyboard.type("12+8.50")
    await page.keyboard.press("Enter")
    assert.equal(await field.inputValue(), "20.50")
    assert.equal(await text(page, "minor"), "2050")
    assert.match(await log(page), /input:20\.50\|change:2050\|$/)
    assert.equal(await text(page, "amount-prev"), "")
    assert.deepEqual(await page.evaluate(() => window.__submits), ["20.50"])
    assert.equal(await page.evaluate(() => (document.querySelector("#log").textContent.match(/change:2050/g) || []).length), 1, "the browser's own change event must not repeat OnChange")
    await context.close()
  })

  await check("blur replaces the sum with its answer without submitting", async () => {
    const { context, page } = await open()
    const field = page.locator("#amount")
    await field.fill("")
    await field.click()
    await page.keyboard.type("7+0.5")
    await page.locator("#elsewhere").click()
    assert.equal(await field.inputValue(), "7.50")
    assert.equal(await text(page, "minor"), "750")
    assert.match(await log(page), /input:7\.50\|change:750\|$/)
    assert.deepEqual(await page.evaluate(() => window.__submits), [])
    await context.close()
  })

  await check("a plain amount on Enter submits as typed", async () => {
    const { context, page } = await open()
    await page.locator("#amount").fill("")
    await page.locator("#amount").click()
    await page.keyboard.type("5.5")
    await page.keyboard.press("Enter")
    assert.equal(await page.locator("#amount").inputValue(), "5.5")
    assert.equal(await text(page, "minor"), "550")
    assert.deepEqual(await page.evaluate(() => window.__submits), ["5.5"])
    await context.close()
  })
} finally {
  await browser.close()
  server.close()
}
if (errors.length) throw new Error(errors.join("\n"))
console.log("currency: ok")
