// Checks in Chromium that the day marks of Calendar follow data that arrives late or
// changes: the count and the accessible name change in place, the focus stays on the
// month button or the day, and axe finds nothing. Also the first day of the week, for
// the headers and the Home and End keys, and the plural forms in Arabic. Set SHOTS to a folder outside the
// repository to save pictures of it in each colour mode, width and direction.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { createRequire } from "node:module"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const require = createRequire(import.meta.url)
const dir = await mkdtemp(join(tmpdir(), "widget-calendar-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./calendar"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(require.resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Calendar</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const open = async (query, width = 1280) => {
    const page = await browser.newPage({ viewport: { width, height: 900 } })
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#/" + query)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#todos [data-date]").first().waitFor()
    return page
  }
  const send = (page, counts) => page.locator("#counts").evaluate((el, text) => {
    el.value = text
    el.dispatchEvent(new Event("input", { bubbles: true }))
  }, Object.entries(counts).map(pair => pair.join("=")).join(","))
  let page
  await check("the page starts", async () => { page = await open("") })
  const day = date => page.locator(`#todos [data-date="${date}"]`)
  const reads = async (date, name) => {
    await page.waitForFunction(([date, name]) => document.querySelector(`#todos [data-date="${date}"]`)?.getAttribute("aria-label") === name, [date, name])
      .catch(async () => assert.equal(await day(date).getAttribute("aria-label"), name))
  }

  await check("the numbers of a new month arrive while the focus stays on the month button", async () => {
    const next = page.locator("#todos").getByRole("button", { name: "Next month" })
    await next.focus()
    await page.keyboard.press("Enter")
    await reads("2027-01-20", "2027-01-20")
    await send(page, { "2027-01-20": 4 })
    await reads("2027-01-20", "2027-01-20, 4 events")
    assert.equal(await day("2027-01-20").innerText(), "204")
    assert.equal(await next.evaluate(el => el === document.activeElement), true, "the month button lost the focus")
  })

  await check("a changed number keeps the focused day, its element and its place in the tab order", async () => {
    await day("2027-01-20").focus()
    const cell = await day("2027-01-20").elementHandle()
    for (const [counts, name] of [[{ "2027-01-20": 3 }, "2027-01-20, 3 events"], [{}, "2027-01-20"], [{ "2027-01-20": 2 }, "2027-01-20, 2 events"]]) {
      await send(page, counts)
      await reads("2027-01-20", name)
      assert.equal(await cell.evaluate(el => el === document.activeElement && el.tabIndex === 0), true, `after ${name}: the day lost the focus`)
    }
    await page.keyboard.press("ArrowRight")
    assert.equal(await page.evaluate(() => document.activeElement.dataset.date), "2027-01-21")
  })

  await check("a day with no count takes no more room than one with a count", async () => {
    const heights = await page.locator("#todos tbody td").evaluateAll(cells => [...new Set(cells.map(c => Math.round(c.getBoundingClientRect().height)))])
    assert.equal(heights.length, 1, `rows differ in height: ${heights}`)
  })

  await check("axe finds no violations in the calendar", async () => {
    await page.addScriptTag({ content: axe })
    const result = await page.evaluate(async () => {
      const found = await axe.run(document.querySelector("#todos"), { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] } })
      return found.violations.map(v => v.id + ": " + v.help)
    })
    assert.deepEqual(result, [], "axe violations in the calendar")
  })

  await check("weeks start on Saturday: headers, first column, Home and End", async () => {
    const page = await open("?start=6")
    for (const id of ["todos", "period"]) {
      assert.equal(await page.locator(`#${id} th`).first().innerText(), "Sa", `${id}: first header`)
      assert.equal(await page.locator(`#${id} td[data-date]`).first().getAttribute("data-date"), "2026-11-28", `${id}: first day`)
      await page.locator(`#${id} [data-date="2026-12-09"]`).focus()
      for (const [key, want] of [["Home", "2026-12-05"], ["End", "2026-12-11"]]) {
        await page.keyboard.press(key)
        assert.equal(await page.evaluate(() => document.activeElement.dataset.date), want, `${id}: after ${key}`)
      }
    }
    await page.close()
  })

  await check("start=0 is Sunday, and Arabic has a form for each count", async () => {
    const page = await open("?locale=ar&start=0")
    assert.equal(await page.evaluate(() => document.documentElement.dir), "rtl")
    assert.equal(await page.locator("#todos td[data-date]").first().getAttribute("data-date"), "2026-11-29")
    await send(page, { "2026-12-01": 1, "2026-12-02": 2, "2026-12-03": 3, "2026-12-04": 11 })
    await page.waitForFunction(() => /حدثًا/.test(document.querySelector('#todos [data-date="2026-12-04"]').ariaLabel))
    const names = await page.locator("#todos [data-date]").evaluateAll(cells => cells.map(c => c.ariaLabel).filter(n => n.includes(", ") && !n.startsWith("2026-12-21")))
    assert.deepEqual(names, ["2026-12-01, حدث واحد", "2026-12-02, حدثان", "2026-12-03, 3 أحداث", "2026-12-04, 11 حدثًا"])
    await page.close()
  })

  if (process.env.SHOTS) {
    for (const width of [375, 1280]) for (const query of ["", "?locale=ar&start=6"]) {
      const shot = await open(query, width)
      await shot.emulateMedia({ reducedMotion: "reduce" })
      await send(shot, { "2026-12-03": 1, "2026-12-08": 2, "2026-12-21": 12, "2026-12-24": 3 })
      for (const mode of ["light", "dark", "contrast"]) {
        await shot.evaluate(mode => {
          const main = document.querySelector("main")
          main.dataset.theme = mode
          main.style.background = "var(--fw-bg)"
        }, mode)
        await shot.screenshot({ path: join(process.env.SHOTS, `calendar-${width}-${mode}${query ? "-ar-saturday" : ""}.png`), fullPage: true })
      }
      await shot.close()
    }
  }

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("calendar: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
