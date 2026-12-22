// Checks DashboardFlow in Chromium: the tiles stay in the order given, quarters, halves
// and full rows take their share of a four-column grid, Fill gives the last tile of each
// row (the last row too) the room that is left, at the width where quarters become
// halves as well as on a wide screen, a tile that moves keeps its node, what was typed
// and the keyboard focus, a tile that changes its Span keeps its node, and a phone shows
// one column in the order given.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-dashboardflow-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./dashboardflow"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Dashboard</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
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
  async function open(width) {
    const context = await browser.newContext({ viewport: { width, height: 900 } })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#plain").waitFor()
    return { context, page }
  }
  // The tiles of a grid in the order of the document, with the columns of four they take, the share of the
  // grid's width, and their top edge.
  const layout = (page, grid) => page.evaluate(id => {
    const root = document.getElementById(id)
    const width = root.getBoundingClientRect().width
    const gap = parseFloat(getComputedStyle(root).columnGap)
    return [...root.children].map(el => {
      const r = el.getBoundingClientRect()
      return { id: el.dataset.tileId, cols: Math.round((r.width + gap) / ((width + gap) / 4)), share: Math.round(100 * r.width / width), top: Math.round(r.top) }
    })
  }, grid)
  const shares = async (page, grid) => (await layout(page, grid)).map(t => t.id + ":" + t.cols)
  const order = async (page, grid) => (await layout(page, grid)).map(t => t.id).join("")
  const focused = page => page.evaluate(() => document.activeElement.id)

  const wide = await open(1280)
  const page = wide.page

  await check("tiles come in the order given, each in a labelled section with a heading", async () => {
    assert.equal(await order(page, "plain"), "abcde")
    const names = await page.evaluate(() => [...document.querySelectorAll("#plain > section")].map(s => {
      const h = s.querySelector("h3")
      return [s.getAttribute("aria-labelledby") === h.querySelector("[id]").id, h.textContent.trim()]
    }))
    assert.deepEqual(names, ["a", "b", "c", "d", "e"].map(id => [true, "Tile " + id]))
  })

  await check("quarters, halves and full rows take their share, and Fill gives the room left", async () => {
    // a b c fill a row of four columns; d alone starts the next; e is a full row.
    assert.deepEqual(await shares(page, "plain"), ["a:1", "b:1", "c:2", "d:1", "e:4"])
    assert.deepEqual(await shares(page, "filled"), ["a:1", "b:1", "c:2", "d:4", "e:4"])
  })

  await check("between the medium and large breakpoints a quarter is a half, and Fill follows", async () => {
    const { context, page: mid } = await open(900)
    assert.deepEqual(await shares(mid, "plain"), ["a:2", "b:2", "c:2", "d:2", "e:4"])
    assert.deepEqual(await shares(mid, "filled"), ["a:2", "b:2", "c:2", "d:2", "e:4"])
    // Without b the quarters pair up differently: d is alone in its row, and only Fill widens it.
    await mid.locator("#hide-b").click()
    assert.deepEqual(await shares(mid, "plain"), ["a:2", "c:2", "d:2", "e:4"])
    assert.deepEqual(await shares(mid, "filled"), ["a:2", "c:2", "d:4", "e:4"])
    await context.close()
  })

  await check("a tile that changes its Span keeps its node, and the rows fill again", async () => {
    await page.evaluate(() => { document.querySelector("#filled > [data-tile-id=a]").mark = "kept" })
    await page.locator("#wider-a").click()
    assert.equal(await page.evaluate(() => document.querySelector("#filled > [data-tile-id=a]").mark), "kept")
    // a (half) and b (quarter) leave a quarter, so b takes it; c (half) and d (quarter) do the same for d.
    assert.deepEqual(await shares(page, "filled"), ["a:2", "b:2", "c:2", "d:2", "e:4"])
  })

  await check("hiding and adding a tile leaves the others as they are", async () => {
    await page.evaluate(() => { for (const el of document.querySelectorAll("#plain > section")) el.mark = el.dataset.tileId })
    await page.locator("#plain-in-d").fill("kept text")
    await page.locator("#hide-b").click()
    assert.equal(await order(page, "plain"), "acde")
    await page.locator("#add-f").click()
    assert.equal(await order(page, "plain"), "acdef")
    const marks = await page.evaluate(() => [...document.querySelectorAll("#plain > section")].map(el => el.mark ?? null))
    assert.deepEqual(marks, ["a", "c", "d", "e", null])
    assert.equal(await page.locator("#plain-in-d").inputValue(), "kept text")
  })

  await check("a tile that moves keeps its node, what was typed in it and the keyboard focus", async () => {
    await page.locator("#plain-in-e").fill("typed in e")
    await page.evaluate(() => { for (const el of document.querySelectorAll("#plain > section")) el.mark = el.dataset.tileId })
    await page.locator("#plain-front-e").focus()
    assert.equal(await focused(page), "plain-front-e")
    await page.keyboard.press("Enter")
    assert.equal(await order(page, "plain"), "eacdf")
    assert.equal(await focused(page), "plain-front-e", "focus stays on the button of the tile that moved")
    assert.equal(await page.locator("#plain-in-e").inputValue(), "typed in e")
    const marks = await page.evaluate(() => [...document.querySelectorAll("#plain > section")].map(el => el.mark))
    assert.deepEqual(marks, ["e", "a", "c", "d", "f"], "no tile was drawn again")
    // The keyboard goes on from the moved tile, and the other grid moved the same way.
    await page.keyboard.press("Tab")
    assert.equal(await focused(page), "plain-in-a")
    assert.equal(await order(page, "filled"), "eacdf")
    // The tab order is the document order.
    await page.locator("#plain-front-f").focus()
    await page.keyboard.press("Enter")
    assert.equal(await order(page, "plain"), "feacd")
    assert.equal(await focused(page), "plain-front-f")
  })

  await wide.context.close()

  await check("a phone shows one column in the order given", async () => {
    const { context, page: phone } = await open(390)
    const tiles = await layout(phone, "filled")
    assert.deepEqual(tiles.map(t => t.id).join(""), "abcde")
    assert.ok(tiles.every(t => t.share === 100), "every tile takes the whole width: " + JSON.stringify(tiles))
    assert.ok(tiles.every((t, i) => i === 0 || t.top > tiles[i - 1].top), "every tile is below the one before")
    assert.equal(await phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no sideways scroll")
    await context.close()
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("dashboardflow: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
