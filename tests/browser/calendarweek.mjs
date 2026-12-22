// Checks the week column of Calendar in Chromium: the summary beside each week on
// desktop, under it on phones, both directions, the grid's keyboard keys that step over
// it, and axe on the grid. Nothing leaves the machine: the page is served locally.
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
const dir = await mkdtemp(join(tmpdir(), "widget-calendarweek-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./calendarweek"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(require.resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Calendar week</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  await page.locator("#cal-ltr [data-week-part=cell]").first().waitFor()

  // The geometry of the first week of each calendar, read in the page.
  const geometry = id => page.evaluate(id => {
    const grid = document.querySelector(`#${id} table`)
    const row = grid.querySelector("tbody tr")
    const box = el => el.getBoundingClientRect()
    const days = [...row.querySelectorAll("td[data-date]")].map(box)
    const summary = row.querySelector("[data-week-part=cell]")
    const line = grid.querySelector("[data-week-part=line]")
    const lineStyle = getComputedStyle(line)
    return {
      table: box(grid).width,
      days: days.map(b => ({ left: b.left, right: b.right, top: b.top, bottom: b.bottom })),
      summary: summary.offsetParent === null || getComputedStyle(summary).display === "none" ? null : box(summary),
      lineDisplay: lineStyle.display,
      line: lineStyle.display === "none" ? null : box(line),
      rowBottom: box(row).bottom,
      nextRowTop: box(row.nextElementSibling.nextElementSibling ?? row.nextElementSibling).top,
    }
  }, id)

  await check("desktop: the summary is the eighth column, beside the week, and the line is hidden", async () => {
    const g = await geometry("cal-ltr")
    assert.equal(g.lineDisplay, "none", "the phone line shows on desktop")
    assert.ok(g.summary, "the summary is not shown on desktop")
    assert.ok(g.summary.left >= Math.max(...g.days.map(d => d.right)) - 1, "the summary is not after the last day")
    assert.ok(Math.abs(g.summary.top - g.days[0].top) < 2, "the summary is not on the week's row")
    assert.equal(await page.locator("#cal-ltr [data-week-part=head]").isVisible(), true)
  })

  await check("desktop, right to left: the summary is the eighth column at the start of the row", async () => {
    const g = await geometry("cal-rtl")
    assert.ok(g.summary, "the summary is not shown in the right-to-left calendar")
    assert.ok(g.summary.right <= Math.min(...g.days.map(d => d.left)) + 1, "the summary is not before the first day")
  })

  await check("keyboard: the arrow, Home and End keys step over the summary", async () => {
    await page.locator('#cal-ltr [data-date="2026-12-09"]').focus()
    const at = () => page.evaluate(() => document.activeElement.getAttribute("data-date") ?? document.activeElement.getAttribute("data-week-part"))
    const steps = [["ArrowRight", "2026-12-10"], ["ArrowDown", "2026-12-17"], ["End", "2026-12-19"], ["Home", "2026-12-13"], ["ArrowLeft", "2026-12-12"], ["ArrowUp", "2026-12-05"]]
    for (const [key, want] of steps) {
      await page.keyboard.press(key)
      assert.equal(await at(), want, `after ${key}`)
    }
    assert.equal(await page.locator("#cal-ltr [data-week-part=cell]").first().evaluate(el => el.tabIndex), -1, "the summary takes a tab stop")
  })

  await check("axe finds no violations in the grid", async () => {
    await page.addScriptTag({ content: axe })
    const result = await page.evaluate(async () => {
      const found = await axe.run(document.querySelector("#cal-ltr"), { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] } })
      return found.violations.map(v => v.id + ": " + v.help)
    })
    assert.deepEqual(result, [], "axe violations in the calendar grid")
  })

  await page.setViewportSize({ width: 375, height: 900 })

  await check("phone: the summary moves under its week as a full-width line, both directions", async () => {
    for (const id of ["cal-ltr", "cal-rtl"]) {
      const g = await geometry(id)
      assert.equal(g.summary, null, `${id}: the eighth-column summary is still shown on a phone`)
      assert.notEqual(g.line, null, `${id}: no line under the week on a phone`)
      assert.ok(Math.abs(g.line.width - g.table) < 2, `${id}: the line is not the full width of the grid`)
      assert.ok(g.line.top >= g.rowBottom - 1 && g.line.top < g.nextRowTop, `${id}: the line is not under its week`)
    }
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true, "the page scrolls sideways on a phone")
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("calendarweek: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
