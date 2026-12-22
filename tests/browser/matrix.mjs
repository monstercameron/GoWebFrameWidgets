// Checks MatrixTable in Chromium: that the cells of every row start where the heading of
// their column does whatever the row labels say, in both reading directions and from a phone
// to a wide screen, that the figures of a Numeric table end under each other, that the
// heading and the row labels stay in place while the table scrolls, and axe.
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
      for (const id of ["year", "quarter"]) {
        await check(`${id} at ${width} px, ${route}: every cell stands under its heading`, async () => {
          const [head, ...rows] = await lines(page, id)
          assert.ok(rows.length > 5, `${rows.length} rows`)
          assert.equal(head.cells.length, width < 768 ? 2 : id === "year" ? 13 : 4, "columns")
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
    await check(`the figures of a Numeric table end under each other, ${route}`, async () => {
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
        const role = el => el.closest("[role=columnheader], [role=rowheader], [role=gridcell]")?.getAttribute("role")
        return { scrolled: [Math.abs(grid.scrollLeft), grid.scrollTop], corner: role(corner), label: role(label), heading: role(heading) }
      })
      assert.deepEqual(got, { scrolled: [400, 100], corner: "columnheader", label: "rowheader", heading: "columnheader" })
    })
    await page.context().close()
  }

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
