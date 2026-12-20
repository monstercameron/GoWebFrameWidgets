import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const dir = await mkdtemp(join(tmpdir(), "widget-lifecycle-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
try {
  for (const tag of ["fwdev", "production"]) {
    const wasm = join(dir, tag + ".wasm")
    execFileSync("go", ["build", "-tags", tag, "-o", wasm, "./lifecycle"], {
      env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit",
    })
    const page = await browser.newPage({ viewport: { width: 375, height: 540 } })
    page.setDefaultTimeout(8000)
    const errors = []
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|FW-CONC/.test(msg.text())) errors.push(msg.text())
    })
    // A fresh, secure loopback origin provides real IndexedDB without a second server.
    await page.route("http://127.0.0.1/**", route => {
      if (route.request().url().endsWith("/app.wasm")) return route.fulfill({ path: wasm, contentType: "application/wasm" })
      return route.fulfill({ contentType: "text/html", body: '<!doctype html><div id="app"></div>' })
    })
    await page.goto("http://127.0.0.1/")
    await page.addScriptTag({ path: join(goRoot, "lib", "wasm", "wasm_exec.js") })
    await page.evaluate(async () => {
      const go = new Go()
      const { instance } = await WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject)
      void go.run(instance)
    })
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    const $ = selector => page.locator(selector)
    const qty = $("#order-qty")
    const submit = $("#order button[type=submit]")
    await qty.fill("")
    await submit.click()
    assert.equal(await qty.getAttribute("aria-invalid"), "true")
    assert.ok(await qty.evaluate(el => document.activeElement === el))
    assert.equal(await $("#calls").innerText(), "0")
    await qty.fill("17")
    await qty.press("Enter")
    await $("#status").getByText("pending").waitFor()
    await $("#order [aria-busy=true]").first().waitFor()
    await $("#order").evaluate(el => el.requestSubmit())
    assert.equal(await $("#calls").innerText(), "1")
    await $("#resume").click()
    await $("#status").getByText("stored 17").waitFor()
    assert.ok(await page.evaluate(async () => (await indexedDB.databases()).some(db => db.name === "widget-test")))
    await page.evaluate(() => window.scrollTo(0, 0))
    const log = $("[role=log]")
    const atEnd = () => log.evaluate(el => el.scrollHeight - el.clientHeight - el.scrollTop <= 1)
    await $("#stream").click()
    assert.ok(await atEnd())
    assert.equal(await page.evaluate(() => window.scrollY), 0)
    await log.evaluate(el => { el.scrollTop = 40 })
    const latest = page.getByRole("button", { name: "Latest" })
    await latest.waitFor()
    await $("#stream").click()
    assert.equal(await log.evaluate(el => el.scrollTop), 40)
    await latest.click()
    assert.ok(await atEnd())
    await qty.fill("21")
    await submit.click()
    await $("#status").getByText("pending").waitFor()
    assert.equal(await $("#calls").innerText(), "2")
    await $("#leave").click()
    await $("#away").getByText("cancelled").waitFor()
    assert.deepEqual(errors, [], tag + " browser errors")
    await page.close()
    console.log(tag, "typed saves, IndexedDB, scrollback and navigation passed")
  }
} finally {
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
