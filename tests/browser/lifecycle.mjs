import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const dir = await mkdtemp(join(tmpdir(), "widget-lifecycle-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
// Chromium can issue a second request outside the routing interceptor for
// a download. Use a loopback origin so the browser reads the real response.
const server = createServer((req, res) => {
  if (req.url === "/file.csv") {
    res.writeHead(200, { "Content-Type": "text/csv" })
    res.end("total\n17")
    return
  }
  res.writeHead(200, { "Content-Type": "text/html" })
  res.end('<!doctype html><div id="app"></div>')
})
try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const tag of ["fwdev", "production"]) {
    const wasm = join(dir, tag + ".wasm")
    execFileSync("go", ["build", "-tags", tag, "-o", wasm, "./lifecycle"], {
      env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit",
    })
    const timezoneId = tag === "fwdev" ? "America/Los_Angeles" : "Asia/Tokyo"
    const page = await browser.newPage({ timezoneId, viewport: { width: 375, height: 540 } })
    page.setDefaultTimeout(8000)
    const errors = []
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|FW-CONC/.test(msg.text())) errors.push(msg.text())
    })
    await page.route(origin + "/app.wasm", route => route.fulfill({ path: wasm, contentType: "application/wasm" }))
    await page.goto(origin)
    await page.addScriptTag({ path: join(goRoot, "lib", "wasm", "wasm_exec.js") })
    await page.evaluate(async () => {
      const go = new Go()
      const { instance } = await WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject)
      void go.run(instance)
    })
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    const $ = selector => page.locator(selector)
    assert.equal(await $("#leave").getAttribute("href"), "#/away")
    assert.equal(await $("#new-tab").getAttribute("href"), "#/away")
    assert.equal(await $("#download").getAttribute("href"), "/file.csv")
    const [file] = await Promise.all([page.waitForEvent("download"), $("#download").click()])
    assert.equal(file.suggestedFilename(), "report.csv")
    assert.equal(await file.failure(), null)
    assert.equal(await readFile(await file.path(), "utf8"), "total\n17")
    for (const [link, modifiers] of [["#leave", ["ControlOrMeta"]], ["#new-tab", []]]) {
      const [tab] = await Promise.all([page.context().waitForEvent("page"), $(link).click({ modifiers })])
      await tab.waitForURL("**/#/away")
      if (link === "#new-tab") assert.ok(await tab.evaluate(() => window.opener === null))
      await tab.close()
      assert.ok(await $("#order").isVisible(), "browser navigation leaves source form mounted")
    }
    const local = $("#local-time")
    const committed = $("#committed-time")
    assert.equal(await page.evaluate(() => Intl.DateTimeFormat().resolvedOptions().timeZone), timezoneId)
    for (const value of ["2024-02-29T09:00", "2026-11-01T01:30"]) {
      await local.fill(value)
      assert.equal(await committed.innerText(), value)
    }
    // Dispatch the native value explicitly for subsecond precision.
    for (const fraction of [".250", ".500"]) {
      await local.evaluate((el, suffix) => {
        el.value = "2026-11-01T01:30:01" + suffix
        for (const name of ["input", "change"]) el.dispatchEvent(new Event(name, {bubbles: true}))
      }, fraction)
      const valid = fraction === ".500"
      assert.equal(await local.evaluate(el => el.validity.valid), valid)
      assert.equal(await local.getAttribute("aria-invalid"), String(!valid))
      assert.equal(await committed.innerText(), valid ? await local.inputValue() : "2026-11-01T01:30")
    }
    const directory = $("#directory")
    const lookup = $("#lookup")
    await directory.getByRole("button", {name: "Select visible"}).click()
    assert.equal(await $("#count").innerText(), "1")
    assert.equal(await directory.getByText("48 added", {exact: true}).count(), 1)
    await directory.getByRole("button", {name: "Show 47 more"}).press("Enter")
    assert.equal(await directory.getByRole("button", {name: /^Remove /}).count(), 49)
    assert.ok(await directory.evaluate(el => el.scrollWidth <= el.clientWidth))
    await lookup.fill("Destination 2")
    await lookup.press("Escape")
    await $("#refresh").click()
    assert.equal(await lookup.getAttribute("aria-expanded"), "false")
    assert.equal(await page.locator(":focus").getAttribute("id"), "refresh")
    assert.equal(await directory.getByRole("button", {name: "Remove Destination 49"}).count(), 1)
    await lookup.fill("")
    await lookup.press("Backspace")
    assert.equal(await $("#count").innerText(), "2")
    assert.equal(await directory.getByText("Destination 49 removed", {exact: true}).count(), 1)
    assert.equal(await page.locator(":focus").getAttribute("id"), "lookup")
    assert.ok(await directory.evaluate(el => el.scrollWidth <= el.clientWidth))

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
    assert.equal(new URL(page.url()).hash, "#/away")
    assert.deepEqual(errors, [], tag + " browser errors")
    await page.close()
    console.log(tag, "typed saves, IndexedDB, scrollback and navigation passed")
  }
} finally {
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
