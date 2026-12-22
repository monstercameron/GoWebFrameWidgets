// Checks MatrixTable in Chromium: that the cells of every row start where the heading of
// their column does whatever the row labels say, in both reading directions and from a phone
// to a wide screen, that the figures of a Numeric table share the end edge, that the
// heading and the row labels stay in place while the table scrolls, that a total stays
// under the rows it adds up when they are sorted by value, that the summary is a column like
// the periods for the keyboard and the last step on a phone, that an Unsorted table has no
// buttons in its heading, and axe.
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
const dir = await mkdtemp(join(tmpdir(), "widget-matrix-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./matrix"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(require.resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Matrix table</title><div id="app"></div><script src="/exec.js"></script>' +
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

// The boxes of every visible line of a table: its heading first, then each row.
const lines = (page, id) => page.locator("#" + id).evaluate(grid => [...grid.querySelectorAll("[role=row]")].map(row => ({
  key: row.dataset.rowKey ?? "heading",
  cells: [...row.children].filter(el => getComputedStyle(el).display !== "none").map(el => {
    const { left, right } = el.getBoundingClientRect()
    return { left, right }
  }),
})))

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(width, route = "/") {
    const context = await browser.newContext({ viewport: { width, height: 1600 } })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#year [role=gridcell]").first().waitFor()
    return page
  }

  for (const route of ["/", "/ar"]) {
    for (const width of [375, 768, 900, 1280, 1920]) {
      const page = await open(width, route)
      for (const [id, columns] of [["year", 13], ["quarter", 4], ["totals", 14], ["fixed", 4]]) {
        await check(`${id} at ${width} px, ${route}: every cell stands under its heading`, async () => {
          const [head, ...rows] = await lines(page, id)
          assert.ok(rows.length > 3, `${rows.length} rows`)
          assert.equal(head.cells.length, width < 768 ? 2 : columns, "columns")
          for (const row of rows) {
            assert.equal(row.cells.length, head.cells.length, row.key + ": columns")
            row.cells.forEach((cell, i) => {
              assert.ok(Math.abs(cell.left - head.cells[i].left) < 0.5, `${row.key}, column ${i}: starts at ${cell.left}, the heading at ${head.cells[i].left}`)
              assert.ok(Math.abs(cell.right - head.cells[i].right) < 0.5, `${row.key}, column ${i}: ends at ${cell.right}, the heading at ${head.cells[i].right}`)
            })
          }
        })
      }
      await check(`the page does not scroll sideways at ${width} px, ${route}`, async () => {
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true)
      })
      await page.context().close()
    }
  }

  for (const route of ["/", "/ar"]) {
    const page = await open(1280, route)
    await check(`the figures of a Numeric table share the end edge, ${route}`, async () => {
      // The end of the text itself, not of its box.
      const ends = await page.locator("#quarter").evaluate(grid => {
        const rtl = getComputedStyle(grid).direction === "rtl"
        return [...grid.querySelectorAll('[data-period-key="march"]')].map(el => {
          const range = document.createRange()
          range.selectNodeContents(el)
          const box = range.getBoundingClientRect()
          return rtl ? box.left : box.right
        }).filter(end => end !== 0)
      })
      assert.ok(Math.max(...ends) - Math.min(...ends) < 1, "ends at " + ends)
    })
    await check(`the heading and the row labels stay while the table scrolls, ${route}`, async () => {
      const got = await page.locator("#year").evaluate(async grid => {
        const rtl = getComputedStyle(grid).direction === "rtl"
        grid.style.maxHeight = "10rem"
        grid.scrollLeft = rtl ? -400 : 400
        grid.scrollTop = 100
        await new Promise(requestAnimationFrame)
        const box = grid.getBoundingClientRect()
        const corner = document.elementFromPoint(rtl ? box.right - 20 : box.left + 20, box.top + 10)
        const label = document.elementFromPoint(rtl ? box.right - 20 : box.left + 20, box.top + 100)
        const heading = document.elementFromPoint(box.left + box.width / 2, box.top + 10)
        const role = el => {
          const cell = el.closest("[role=columnheader], [role=rowheader], [role=gridcell]")
          return cell && cell.getAttribute("role") + (cell.dataset.periodKey ? " of a period" : "")
        }
        return { scrolled: [Math.abs(grid.scrollLeft), grid.scrollTop], corner: role(corner), label: role(label), heading: role(heading) }
      })
      assert.deepEqual(got, { scrolled: [400, 100], corner: "columnheader", label: "rowheader", heading: "columnheader of a period" })
    })
    await page.context().close()
  }

  const keys = (page, id) => page.locator(`#${id} [data-row-key]`).evaluateAll(rows => rows.map(row => row.dataset.rowKey))
  const heading = (page, id, key) => page.locator(`#${id} [role=columnheader][data-period-key=${key}]`)

  await check("sorting by value leaves the total under its rows", async () => {
    const page = await open(1280)
    assert.deepEqual(await keys(page, "totals"), ["short", "long", "mid", "total"])
    await heading(page, "totals", "january").locator("button").click()
    assert.deepEqual(await keys(page, "totals"), ["short", "mid", "long", "total"], "$38 is between $5 and $90")
    assert.equal(await heading(page, "totals", "january").getAttribute("aria-sort"), "ascending")
    await heading(page, "totals", "sum").locator("button").click()
    assert.deepEqual(await keys(page, "totals"), ["short", "mid", "long", "total"], "by the sum")
    await heading(page, "totals", "sum").locator("button").click()
    assert.deepEqual(await keys(page, "totals"), ["short", "long", "mid", "total"], "unsorted again")
    await page.context().close()
  })
  await check("the keyboard reaches the summary, and Enter reports it", async () => {
    const page = await open(1280)
    const cells = page.locator("#totals [data-row-key=long] [role=gridcell]")
    await cells.first().focus()
    await page.keyboard.press("End")
    assert.ok(await cells.nth(12).evaluate(el => el === document.activeElement), "End does not reach the summary")
    await page.keyboard.press("Enter")
    assert.equal(await page.locator("#opened").textContent(), "long sum")
    await page.keyboard.press("ArrowDown")
    assert.ok(await page.locator("#totals [data-row-key=mid] [role=gridcell]").nth(12).evaluate(el => el === document.activeElement), "ArrowDown leaves the summary")
    await page.context().close()
  })
  await check("an Unsorted table has plain headings that name the period", async () => {
    const page = await open(1280)
    assert.equal(await page.locator("#fixed [role=columnheader] button").count(), 0)
    assert.equal(await page.locator("#fixed [aria-sort]").count(), 0)
    assert.equal(await page.locator("#fixed").getByRole("columnheader", { name: "February" }).count(), 1)
    await heading(page, "fixed", "february").click()
    assert.deepEqual(await keys(page, "fixed"), ["short", "long", "mid", "total"])
    await page.context().close()
  })
  await check("on a phone the summary is the last step, and an Unsorted table still changes period", async () => {
    const page = await open(375)
    const next = id => page.locator(`:has(> #${id}) > [data-matrix-controls] button`).last()
    for (let i = 0; i < 12; i++) await next("totals").click()
    assert.equal(await heading(page, "totals", "sum").isVisible(), true, "the summary is not shown")
    assert.equal(await page.locator("#totals [data-row-key=total] [role=gridcell]:visible").textContent(), "$20880")
    assert.equal(await next("totals").isDisabled(), true)
    await next("fixed").click()
    assert.equal(await heading(page, "fixed", "february").isVisible(), true)
    await page.context().close()
  })

  await check("axe finds no violations", async () => {
    const page = await open(1280)
    await page.addScriptTag({ content: axe })
    const found = await page.evaluate(async () => (await axe.run("#main", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [])
    await page.context().close()
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("matrix: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
