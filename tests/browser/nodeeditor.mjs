// Checks NodeEditor in Chromium: every drawn line starts at its own node, ends at the node
// it leads to and crosses no node, at first and after a move, a new width, a scroll, a zoom,
// a pan, in the compact column and in a right-to-left page; the lines are behind the nodes
// and out of the accessibility tree; the compact form follows the connections, keeps the
// focus when a new connection reorders it and ends on a graph with a cycle; undo and redo
// work from the editor and from a toolbar of the page.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-nodeeditor-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./nodeeditor"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Card steps</title><div id="app"></div><script src="/exec.js"></script>' +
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
  await page.addScriptTag({ content: axeSource })
  const press = async name => page.getByRole("button", { name, exact: true }).click()
  const frame = () => page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
  const order = () => page.evaluate(() => [...document.querySelectorAll("[data-node]")].map(el => el.dataset.node).join(" "))
  const axe = async () => {
    // A colour on its way to another one is not a colour of the design.
    await page.evaluate(() => Promise.allSettled(document.getAnimations().map(a => a.finished)))
    const found = await page.evaluate(async () => (await axe.run("#editor", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html + n.failureSummary).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  // What is wrong with the lines as they are on the screen now, and how many there are.
  const lines = async () => {
    await frame()
    return page.evaluate(() => {
      const problems = []
      const box = id => document.querySelector(`[data-node="${id}"]`).getBoundingClientRect()
      const near = (a, b) => Math.abs(a - b) < 1.5
      const paths = [...document.querySelectorAll("#editor [data-line]")]
      for (const path of paths) {
        // The line without its arrowhead, which starts at the second M.
        const line = path.cloneNode()
        line.setAttribute("d", "M" + path.getAttribute("d").split("M")[1])
        const m = path.getScreenCTM(), length = line.getTotalLength()
        const at = l => line.getPointAtLength(l).matrixTransform(m)
        // Either "from-to", or "from/port->to/port" for a connection made on the page.
        const [from, to] = path.dataset.line.replace("->", "-").split("-").map(end => end.split("/")[0])
        const onEdge = (p, r) => (near(p.x, r.left) || near(p.x, r.right)) && p.y >= r.top - 1 && p.y <= r.bottom + 1 || (near(p.y, r.top) || near(p.y, r.bottom)) && p.x >= r.left - 1 && p.x <= r.right + 1
        if (!onEdge(at(0), box(from))) problems.push(path.dataset.line + " does not start at its node: " + JSON.stringify([at(0), box(from)]))
        if (!onEdge(at(length), box(to))) problems.push(path.dataset.line + " does not end at its node: " + JSON.stringify([at(length), box(to)]))
        for (let l = 0; l <= length; l += 2) {
          const p = at(l)
          for (const el of document.querySelectorAll("[data-node]")) {
            const r = el.getBoundingClientRect()
            if (p.x > r.left + 2 && p.x < r.right - 2 && p.y > r.top + 2 && p.y < r.bottom - 2) {
              problems.push(path.dataset.line + " runs behind " + el.dataset.node)
              l = length + 1
              break
            }
          }
        }
      }
      return { count: paths.length, problems }
    })
  }
  const good = async (when, count = 5) => assert.deepEqual(await lines(), { count, problems: [] }, when)
  const drawing = () => page.evaluate(() => [...document.querySelectorAll("[data-line]")].map(p => p.getAttribute("d")).join())

  await check("every connection is a line from its node to the next, behind the nodes", async () => {
    await good("at first")
    const state = await page.evaluate(() => {
      const svg = document.querySelector("#editor [data-line]").closest("svg"), list = document.querySelector("[data-node]").parentElement
      return { hidden: svg.getAttribute("aria-hidden"), first: !!(svg.compareDocumentPosition(list) & Node.DOCUMENT_POSITION_FOLLOWING), positioned: getComputedStyle(list).position, events: getComputedStyle(svg).pointerEvents }
    })
    assert.deepEqual(state, { hidden: "true", first: true, positioned: "relative", events: "none" })
    await axe()
  })

  await check("the lines of the selected node stand out", async () => {
    const strong = () => page.evaluate(() => [...document.querySelectorAll('[data-line][data-selected="true"]')].map(p => p.dataset.line).sort())
    assert.deepEqual(await strong(), [])
    await press("Transactions")
    assert.deepEqual(await strong(), ["table-chart", "table-filter"])
    await good("with a node selected")
  })

  await check("the lines follow a move, and undo and redo", async () => {
    const before = await drawing()
    await press("Move Sum down")
    await good("after a move")
    const moved = await drawing()
    assert.notEqual(moved, before)
    const undo = page.locator("#own-undo"), redo = page.locator("#own-redo")
    assert.equal(await undo.isEnabled(), true, "the page's own toolbar follows the history")
    assert.equal(await redo.isEnabled(), false)
    await press("Undo graph change")
    await good("after undo")
    assert.equal(await drawing(), before)
    assert.equal(await undo.isEnabled(), false)
    await redo.click()
    await good("after redo")
    assert.equal(await drawing(), moved)
    await undo.click()
    await press("Redo graph change")
    await press("Undo graph change")
  })

  await check("the lines follow the width, the scroll, the zoom and the pan", async () => {
    for (const width of [1000, 700, 375, 1280]) {
      await page.setViewportSize({ width, height: 900 })
      await good("at " + width)
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no sideways scroll at " + width)
    }
    await press("Zoom in")
    await press("Zoom in")
    await good("at 120%")
    for (let i = 0; i < 5; i++) await press("Zoom out")
    await good("at 70%")
    await press("Pan down")
    await press("Pan left")
    await good("panned")
    await page.evaluate(() => { const c = document.querySelector('[aria-label="Graph"]'); c.style.width = "300px"; c.style.height = "300px" })
    await good("in a small box")
    await page.evaluate(() => { const c = document.querySelector('[aria-label="Graph"]'); c.scrollTop = 120; c.scrollLeft = 40 })
    assert.ok(await page.evaluate(() => document.querySelector('[aria-label="Graph"]').scrollTop > 0), "the graph scrolls")
    await good("scrolled")
    await page.evaluate(() => { document.querySelector('[aria-label="Graph"]').removeAttribute("style") })
    await press("Fit graph")
    await page.evaluate(() => { document.querySelector('[data-node="filter"] p').textContent = "Amount over 100, without the transfers between the accounts of one person" })
    await good("after a node grew")
  })

  await check("a line comes and goes with its connection, which is named by its nodes", async () => {
    await press("Remove connection from Transactions to Chart")
    await good("after a removal", 4)
    await press("Undo graph change")
    await good("after bringing it back")
    // The label of a port is not taken from its ID, and the keyboard connects as before.
    await page.locator('[data-port="filter/rows"]').press("Enter")
    await page.locator('[data-port="note/Rows"]').press("Enter")
    assert.equal(await page.getByRole("button", { name: "Remove connection from Filter to Note", exact: true }).count(), 1)
    await good("after a new connection", 6)
    await press("Undo graph change")
  })

  await check("compact is one column in the order of the connections, through a cycle", async () => {
    await press("Compact")
    assert.equal(await order(), "table filter total chart note")
    await good("compact")
    const lefts = await page.evaluate(() => new Set([...document.querySelectorAll("[data-node]")].map(el => el.getBoundingClientRect().left)).size)
    assert.equal(lefts, 1, "one column")
    await press("Filter")
    assert.deepEqual(await page.evaluate(() => [...new Set([...document.querySelectorAll("[data-port]")].map(p => p.dataset.port.split("/")[0]))]), ["filter"])
    await good("compact with a node open")
    await axe()
    await page.setViewportSize({ width: 375, height: 900 })
    await good("compact on a phone")
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no sideways scroll")
  })

  await check("a connection made in the compact form reorders it and keeps the focus", async () => {
    // Without its two inputs from the cycle, Sum waits for Note.
    await press("Remove connection from Filter to Sum")
    await press("Note")
    await page.locator('[data-port="note/rows"]').press("Enter")
    await press("Sum")
    const before = await order()
    await page.locator('[data-port="total/Rows"]').press("Enter")
    assert.notEqual(await order(), before)
    const at = (await order()).split(" ")
    assert.ok(at.indexOf("note") < at.indexOf("total") && at.indexOf("total") < at.indexOf("chart"), at.join(" "))
    assert.equal(await page.evaluate(() => document.activeElement.dataset.port), "total/Rows")
    await good("after the new connection", 5)
    await press("Undo graph change")
    await press("Undo graph change")
  })

  await check("the lines are mirrored in a right-to-left page", async () => {
    await page.locator("#arabic").click()
    await page.waitForFunction(() => document.documentElement.dir === "rtl")
    await good("compact, right to left")
    await page.locator("#compact").click()
    await page.setViewportSize({ width: 1280, height: 900 })
    await good("right to left")
    assert.ok(await page.evaluate(() => document.querySelector('[data-node="table"]').getBoundingClientRect().left > document.querySelector('[data-node="filter"]').getBoundingClientRect().left))
    await axe()
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("nodeeditor: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
