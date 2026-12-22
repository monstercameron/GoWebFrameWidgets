// Checks kit.TextSelection in Chromium: the caret after an edit, wrapping with
// emoji, toolbar presses, native undo, and Tab, Shift+Tab and Escape-then-Tab.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-selection-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./selection"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Selection</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin)
  await page.waitForFunction(() => window.__FW_WASM_READY__)

  const $ = selector => page.locator(selector)
  const body = () => $("#body")
  const focused = () => page.evaluate(() => document.activeElement.id)
  const edits = async () => Number((await $("#edits").innerText()).split(":")[1])
  // Playwright's fill leaves the caret at the end; the selection is set after it.
  const setValue = async (value, start, end = start) => {
    await body().fill(value)
    await body().evaluate((el, [s, e]) => el.setSelectionRange(s, e), [start, end])
  }
  const selected = () => body().evaluate(el => el.value.slice(el.selectionStart, el.selectionEnd))
  const caret = () => body().evaluate(el => [el.selectionStart, el.selectionEnd])

  await check("Insert keeps the caret after the inserted text in the middle", async () => {
    await setValue("a😀b", 3)
    const before = await edits()
    await $("#stamp").click()
    assert.equal(await body().inputValue(), "a😀[x]b")
    assert.equal(await $("#echo").innerText(), "a😀[x]b", "the Value signal is out of step")
    assert.deepEqual(await caret(), [6, 6])
    assert.equal(await focused(), "body")
    assert.equal(await edits(), before + 1, "a toolbar insert fires OnInput once")
  })

  await check("Wrap with an emoji before the selection keeps the inner text selected", async () => {
    await setValue("😀 hello", 3, 8)
    await $("#bold").click()
    assert.equal(await body().inputValue(), "😀 **hello**")
    assert.equal(await selected(), "hello")
    assert.deepEqual(await caret(), [5, 10])
    assert.equal(await focused(), "body")
  })

  await check("Wrap with an empty selection leaves the caret between", async () => {
    await setValue("ab", 2)
    await $("#link").click()
    assert.equal(await body().inputValue(), "ab[](https://example.com)")
    assert.deepEqual(await caret(), [3, 3])
  })

  await check("Ctrl+Z undoes a toolbar insert", async () => {
    await setValue("a", 1)
    await $("#stamp").click()
    assert.equal(await body().inputValue(), "a[x]")
    await body().focus()
    await page.keyboard.press("Control+z")
    assert.equal(await body().inputValue(), "a")
  })

  await check("Tab indents the selected lines and Shift+Tab outdents them", async () => {
    await setValue("one\ntwo", 0, 7)
    await body().focus()
    await body().evaluate(el => el.setSelectionRange(0, 7))
    await page.keyboard.press("Tab")
    assert.equal(await body().inputValue(), "\tone\n\ttwo")
    assert.equal(await focused(), "body")
    await page.keyboard.press("Shift+Tab")
    assert.equal(await body().inputValue(), "one\ntwo")
    assert.equal(await focused(), "body")
  })

  await check("Tab at a caret inserts a tab", async () => {
    await setValue("ab", 1)
    await body().focus()
    await body().evaluate(el => el.setSelectionRange(1, 1))
    await page.keyboard.press("Tab")
    assert.equal(await body().inputValue(), "a\tb")
    assert.equal(await focused(), "body")
  })

  await check("Escape, then Tab, leaves the field", async () => {
    await setValue("x", 1)
    await body().focus()
    await page.keyboard.press("Escape")
    await page.keyboard.press("Tab")
    assert.equal(await focused(), "bold")
    assert.equal(await body().inputValue(), "x")
  })

  await check("Escape, then Shift+Tab, leaves the field", async () => {
    await setValue("x", 1)
    await body().focus()
    await page.keyboard.press("Escape")
    await page.keyboard.press("Shift+Tab")
    assert.notEqual(await focused(), "body")
    assert.equal(await body().inputValue(), "x")
  })

  await check("Insert into a single-line field keeps the caret", async () => {
    await $("#title").fill("ab")
    await $("#title").evaluate(el => el.setSelectionRange(1, 1))
    await $("#title-stamp").click()
    assert.equal(await $("#title").inputValue(), "a🙂b")
    assert.deepEqual(await $("#title").evaluate(el => [el.selectionStart, el.selectionEnd]), [3, 3])
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Text selection passed")
} finally {
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
