// Checks in Chromium that a narrow or short screen wins over an option that sets the
// same property: every HeadingWidth of a SpecSection becomes one column below the split
// breakpoint, a StatusPipeline of two stages one column on a phone, and a NavRail that
// no longer sticks is as tall as its links with every StickyOffset.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-narrow-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./narrow"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Narrow</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(width, height = 800, path = "/", rtl = false) {
    const context = await browser.newContext({ viewport: { width, height }, reducedMotion: "reduce", colorScheme: rtl ? "dark" : "light" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + path)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator(path === "/" ? "#pipeline" : "#rail").waitFor()
    if (rtl) await page.evaluate(() => { document.documentElement.dir = "rtl" })
    if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `narrow-${path.replaceAll("/", "")}-${width}x${height}${rtl ? "-rtl" : ""}.png`) })
    return { context, page }
  }
  // Where the two children of an element sit, and how much of its width each takes.
  const pair = (page, selector) => page.locator(selector).evaluate(el => {
    const [a, b] = [...el.children].map(c => c.getBoundingClientRect()), width = el.getBoundingClientRect().width
    return { stacked: b.top >= a.bottom, a: a.width / width, b: b.width / width, startFirst: getComputedStyle(el).direction === "rtl" ? a.left >= b.right : a.right <= b.left }
  })
  const stages = "#pipeline [data-count]"
  const oneColumn = (at, what) => assert.ok(at.stacked && at.a > 0.99 && at.b > 0.99, what + " is one column: " + JSON.stringify(at))
  const fits = page => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)

  for (const rtl of [false, true]) {
    for (const width of [320, 360, 767]) {
      await check(`everything is one column at ${width} px, rtl ${rtl}`, async () => {
        const { context, page } = await open(width, 800, "/", rtl)
        for (const id of ["spec", "equal", "compact", "full"]) oneColumn(await pair(page, "#" + id), id)
        oneColumn(await pair(page, stages), "pipeline")
        assert.ok(await fits(page), "no sideways scroll")
        await context.close()
      })
    }

    await check(`the sections stay one column up to the split breakpoint, rtl ${rtl}`, async () => {
      const { context, page } = await open(899, 800, "/", rtl)
      for (const id of ["spec", "equal", "compact", "full"]) oneColumn(await pair(page, "#" + id), id)
      const at = await pair(page, stages)
      assert.ok(at.startFirst && Math.abs(at.a - at.b) < 0.01, "two stages share a wider screen: " + JSON.stringify(at))
      await context.close()
    })

    await check(`from the split breakpoint each width has its own columns, rtl ${rtl}`, async () => {
      const { context, page } = await open(900, 800, "/", rtl)
      const spec = await pair(page, "#spec"), equal = await pair(page, "#equal"), compact = await pair(page, "#compact")
      for (const at of [spec, equal, compact]) assert.ok(at.startFirst && !at.stacked, JSON.stringify(at))
      assert.ok(spec.a < 0.25, JSON.stringify(spec))
      assert.ok(Math.abs(equal.a - equal.b) < 0.01, JSON.stringify(equal))
      assert.ok(compact.a > spec.a && compact.a < equal.a, JSON.stringify(compact))
      oneColumn(await pair(page, "#full"), "full")
      await context.close()
    })
  }

  for (const offset of ["bar", "zero", "wrapped"]) {
    const rail = page => page.locator("#rail").evaluate(el => ({ position: getComputedStyle(el).position, inner: el.scrollHeight - el.clientHeight, height: el.offsetHeight, screen: innerHeight }))
    for (const [width, height] of [[360, 800], [1280, 500]]) {
      await check(`a rail with the offset ${offset} does not scroll inside the page at ${width} x ${height}`, async () => {
        const { context, page } = await open(width, height, "/rail/" + offset)
        const at = await rail(page)
        assert.ok(at.position === "static" && at.inner <= 0 && at.height > at.screen, JSON.stringify(at))
        await context.close()
      })
    }
    await check(`a rail with the offset ${offset} sticks and scrolls on a wide screen`, async () => {
      const { context, page } = await open(1280, 800, "/rail/" + offset)
      const at = await rail(page)
      assert.ok(at.position === "sticky" && at.inner > 0 && at.height <= at.screen, JSON.stringify(at))
      await context.close()
    })
  }

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("narrow: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
