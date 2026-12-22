// Checks Grid in Chromium: for every number of columns, in both text directions and at widths on
// both sides of each breakpoint, how many tracks there are and where each cell sits, with Span,
// Full and FullBelow. Set SHOTS to a directory to keep pictures.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-grid-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./grid"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Grid</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = [], warnings = []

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
  const context = await browser.newContext({ viewport: { width: 1400, height: 800 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => {
    if (msg.type() === "error" || /panic:|fatal error:|unhandled error/.test(msg.text())) errors.push(msg.text())
    if (/gowebframewidgets:/.test(msg.text())) warnings.push(JSON.parse(msg.text()).msg.replace("gowebframewidgets: widgets.", ""))
  })
  await page.goto(origin + "/")
  await page.waitForFunction(() => window.__FW_WASM_READY__)
  const { sm, md } = await page.locator("#page").evaluate(el => ({ sm: Number(el.dataset.sm), md: Number(el.dataset.md) }))
  assert.ok(0 < sm && sm < md, `breakpoints ${sm} and ${md}`)

  // measure gives a grid the width and reads its tracks and where each cell starts and ends,
  // counted in tracks from the inline start.
  const measure = (columns, width) => page.evaluate(({ columns, width }) => {
    document.getElementById("page").style.width = width + "px"
    const outer = document.getElementById("g" + columns)
    const grid = outer.querySelector("[data-columns]")
    const style = getComputedStyle(grid), box = grid.getBoundingClientRect()
    const tracks = style.gridTemplateColumns.split(" ").map(parseFloat), gap = parseFloat(style.columnGap)
    const step = tracks[0] + gap, rtl = style.direction === "rtl"
    return {
      width: box.width, overflow: outer.scrollWidth - outer.clientWidth, tracks: tracks.length,
      cells: [...grid.children].map(cell => {
        const r = cell.getBoundingClientRect(), start = rtl ? box.right - r.right : r.left - box.left
        return { kind: cell.firstElementChild.id.split("-")[2], start: start / step, span: (r.width + gap) / step, top: r.top }
      }),
    }
  }, { columns, width })
  const near = (got, want, what) => assert.ok(Math.abs(got - want) < 0.02, `${what}: got ${got}, want ${want}`)

  const widths = [320, sm - 1, sm - 0.1, sm, sm + 1, (sm + md) / 2, md - 1, md - 0.1, md, md + 1, 1200]
  for (const dir of ["ltr", "rtl"]) {
    await page.evaluate(dir => { document.documentElement.dir = dir }, dir)
    for (let columns = 0; columns <= 4; columns++) {
      for (const width of widths) {
        const at = `${dir}, Columns ${columns}, ${width}px`
        await check(at, async () => {
          const got = await measure(columns, width)
          near(got.width, width, "grid width")
          assert.ok(got.overflow <= 0, "overflows by " + got.overflow)
          if (columns > 0) assert.equal(got.tracks, width < sm ? 1 : Math.min(columns, width < md ? 2 : 4), "tracks")
          const all = columns > 0 && got.tracks === columns
          let column = 0, row = 0, top = null, line = -1
          for (const [i, cell] of got.cells.entries()) {
            const asked = parseInt(cell.kind), below = cell.kind.includes("b"), full = cell.kind.includes("f")
            const own = columns === 0 ? 1 : Math.min(asked, got.tracks)
            const want = full || (below && columns > 0 && !all) ? got.tracks : own
            if (column + want > got.tracks) { column = 0; row++ }
            near(cell.span, want, `cell ${i} (${cell.kind}) span`)
            near(cell.start, column, `cell ${i} (${cell.kind}) start`)
            if (row !== line) {
              assert.ok(top === null || cell.top > top + 1, `cell ${i} (${cell.kind}) starts a row`)
              top = cell.top
              line = row
            } else near(cell.top, top, `cell ${i} (${cell.kind}) shares its row`)
            column += want
          }
        })
      }
    }
  }

  await check("development warnings name the items whose FullBelow has no effect", async () => {
    const auto = [1, 3, 4, 5, 6].map(i => `Grid "g0": Items[${i}].FullBelow does nothing in an auto-fit grid; set Columns.`)
    const both = [0, 1, 2, 3, 4].map(columns => `Grid "g${columns}": Items[9] sets Full and FullBelow; Full wins.`)
    assert.deepEqual(warnings.toSorted(), [...auto, ...both].toSorted())
  })

  if (process.env.SHOTS) {
    for (const [dir, width] of [["ltr", 360], ["rtl", 700], ["ltr", 1000]]) {
      await page.evaluate(({ dir, width }) => { document.documentElement.dir = dir; document.getElementById("page").style.width = width + "px" }, { dir, width })
      await page.screenshot({ path: join(process.env.SHOTS, `grid-${dir}-${width}.png`), fullPage: true })
    }
  }

  assert.deepEqual(errors, [], "console errors or page errors")
  console.log("grid: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
