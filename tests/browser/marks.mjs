// Checks in Chromium that a mark beside a label keeps its size when the label wraps or is
// one long word: the options of RadioGroup and CheckboxGroup in every layout, Checkbox,
// Switch, ChangeReview, TransferList, the options of MultiSelect and the checks of Menu.
// Only the text gives way; it stays inside its row and its lines start at one edge. At 330 px, the width of a drawer,
// and on a tablet, where cards are in columns. SCREENSHOTS=<dir> keeps pictures.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-marks-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./marks"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Marks</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

// What to measure: the container, its rows, the mark in a row, how many rows there are,
// and the token that sets the width of the mark for each size of the control.
const check = { sm: "--fw-check-size-sm", md: "--fw-check-size", lg: "--fw-check-size-lg" }
const track = { sm: "--fw-switch-w-sm", md: "--fw-switch-w", lg: "--fw-switch-w-lg" }
const groups = ["cards", "cards-described", "stack", "stack-described", "inline"].flatMap(n => ["radio-" + n, "check-" + n]).concat("radio-columns", "radio-columns-described")
const box = ":scope > [data-state]"
const cases = [
  ...groups.map(id => ({ id, row: "label", mark: "input", rows: 3, token: check, square: true })),
  { id: "checkbox", row: '[role="checkbox"]', mark: box, rows: 6, token: check, square: true },
  { id: "switch", row: '[role="switch"]', mark: ":scope > [data-on]", rows: 6, token: track },
  { id: "review", row: '[role="checkbox"]', mark: box, rows: 3, token: check, square: true },
  { id: "transfer", row: '[role="checkbox"]', mark: box, rows: 3, token: check, square: true },
]
const option = { row: '[role="option"]', mark: ':scope > [aria-hidden="true"]', rows: 3, token: { sm: "--fw-text-base", md: "--fw-text-base", lg: "--fw-text-base" } }
// The labels of a menu stay on one line and the panel scrolls, so only the mark is checked.
const entry = { row: '[role^="menuitem"]', mark: ':scope > [aria-hidden="true"]', rows: 3, token: { sm: "--fw-text-lg", md: "--fw-text-lg", lg: "--fw-text-lg" }, scrolls: true }

// measure returns, for each row, the size of its mark, the size the token asks for, the
// lines of its label, and how far the row's content sticks out of the row and the row out
// of the container.
const measure = (container, { row, mark, token }) => container.evaluate((root, { row, mark, token }) => {
  const probe = document.createElement("div")
  probe.style.cssText = `position: absolute; width: var(${token})`
  root.append(probe)
  const want = probe.getBoundingClientRect().width
  probe.remove()
  const outer = root.getBoundingClientRect()
  return [...root.querySelectorAll(row)].map(r => {
    const m = r.querySelector(mark), box = m.getBoundingClientRect(), rect = r.getBoundingClientRect()
    // The words for a screen reader only are out of the flow.
    const label = [...r.children].filter(el => el !== m && getComputedStyle(el).position !== "absolute").sort((a, b) => b.textContent.length - a.textContent.length)[0]
    const words = document.createRange()
    words.selectNodeContents(label)
    const text = words.getBoundingClientRect()
    // Where each line starts, from the side the text starts on.
    const rtl = getComputedStyle(r).direction === "rtl", starts = new Map()
    for (const l of words.getClientRects()) {
      const top = Math.round(l.top), start = rtl ? text.right - l.right : l.left - text.left
      starts.set(top, Math.min(starts.get(top) ?? Infinity, start))
    }
    return {
      width: box.width, height: box.height, want,
      lines: starts.size,
      ragged: Math.max(...starts.values()),
      out: Math.max(rect.left - text.left, text.right - rect.right, rect.left - box.left, box.right - rect.right, outer.left - rect.left, rect.right - outer.right),
      overlap: Math.min(text.right, box.right) - Math.max(text.left, box.left),
    }
  })
}, { row, mark, token })

function verify(name, c, rows, wraps) {
  const seen = `${name}: ${JSON.stringify(rows)}`
  assert.equal(rows.length, c.rows, `${seen}: number of rows`)
  for (const r of rows) {
    assert.ok(r.want > 10 && Math.abs(r.width - r.want) < 0.1, `${seen}: a mark is ${r.width} px wide, want ${r.want}`)
    if (c.square) assert.ok(Math.abs(r.height - r.width) < 0.1, `${seen}: a mark is not square`)
    assert.ok(c.scrolls || r.out < 1, `${seen}: a row sticks out by ${r.out} px`)
    assert.ok(r.ragged < 1, `${seen}: a line of the label starts ${r.ragged} px in`)
    assert.ok(r.overlap < 1, `${seen}: the text covers the mark`)
  }
  // Without this the check would pass on labels that fit.
  if (wraps) assert.ok(rows.filter(r => r.lines > 1).length >= c.rows * 2 / 3, `${seen}: the long labels do not wrap`)
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  const failures = []
  const run = async (name, fn) => {
    try { await fn() } catch (e) { failures.push(name + "\n" + e.message) }
  }
  for (const [width, direction, mode, size] of [[330, "ltr", "light", "md"], [330, "rtl", "light", "md"], [330, "ltr", "dark", "sm"], [330, "rtl", "dark", "lg"], [900, "ltr", "light", "md"], [900, "rtl", "dark", "md"]]) {
    const at = `${width}px ${direction} ${mode} ${size}`
    const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(`${origin}/#/${direction}/${mode}/${size}`)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#radio-cards").waitFor()
    await page.evaluate(() => document.fonts.ready)
    if (process.env.SCREENSHOTS) await page.screenshot({ path: join(process.env.SCREENSHOTS, `marks-${width}-${direction}-${mode}-${size}.png`), fullPage: true })
    for (const c of cases) {
      await run(`${at} ${c.id}`, async () => verify(c.id, c, await measure(page.locator("#" + c.id), { ...c, token: c.token[size] }), width === 330 || c.id.startsWith("radio-columns")))
    }
    await run(`${at} page`, async () => assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways"))
    await run(`${at} multi`, async () => {
      await page.locator("#multi").press("ArrowDown")
      const list = page.getByRole("listbox")
      await list.waitFor()
      if (process.env.SCREENSHOTS) await page.screenshot({ path: join(process.env.SCREENSHOTS, `marks-${width}-${direction}-${mode}-multi.png`) })
      verify("multi", option, await measure(list, { ...option, token: option.token[size] }), width === 330)
      await page.keyboard.press("Escape")
    })
    await run(`${at} menu`, async () => {
      await page.locator("#menu").click()
      const list = page.getByRole("menu")
      await list.waitFor()
      if (process.env.SCREENSHOTS) await page.screenshot({ path: join(process.env.SCREENSHOTS, `marks-${width}-${direction}-${mode}-menu.png`) })
      verify("menu", entry, await measure(list, { ...entry, token: entry.token[size] }), false)
      await page.keyboard.press("Escape")
    })
    await context.close()
  }
  assert.deepEqual(failures, [], failures.join("\n\n"))
  assert.deepEqual(errors, [], "browser errors")
  console.log("Mark checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
