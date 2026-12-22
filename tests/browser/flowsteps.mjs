// Checks FlowSteps in Chromium: each kind has its own outline, the line into each step
// but the last is drawn and decorative, a long label wraps at 320 px without sideways
// scroll, the mark sits on the start side in right-to-left text, and the outlines and
// lines keep their borders in forced-colors mode and in print.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-flowsteps-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./flowsteps"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Flow</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const url = new URL(req.url, "http://127.0.0.1")
  const [type, body] = files[url.pathname] || ["text/html", page0]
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
    const context = await browser.newContext({ viewport: { width, height: 800 } })
    await context.route(/.*/, route => route.request().url().startsWith(origin) ? route.continue() : route.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page }
  }
  // The outline and line rules, read from the rendered steps.
  const outlines = page => page.evaluate(() => [...document.querySelectorAll("#flow li")].map(li => {
    const mark = li.querySelector(`span[data-kind="${li.dataset.kind}"]`)
    const style = getComputedStyle(mark)
    return { kind: li.dataset.kind, style: style.borderTopStyle, width: style.borderTopWidth, radius: style.borderTopLeftRadius, box: mark.getBoundingClientRect().width }
  }))

  const wide = await open(1280)
  const { page } = wide
  await check("every kind has its own outline and the text names it", async () => {
    await page.locator("#flow").waitFor()
    const marks = await outlines(page)
    assert.deepEqual(marks.map(m => m.kind), ["start", "condition", "action", "end"])
    assert.deepEqual(marks.map(m => m.style), ["solid", "dashed", "solid", "double"], "outline style per kind")
    assert.equal(marks[0].width, "2px")
    assert.equal(marks[3].width, "3px", "the end outline is thick enough to show both lines of a double border")
    assert.notEqual(marks[0].radius, marks[2].radius, "start and action are told apart by shape too")
    assert.equal(await page.locator("#flow").getAttribute("role"), "list")
    assert.equal(await page.getByRole("list", { name: 'Flow of "Big bills"' }).count(), 1)
    assert.match(await page.locator('#flow li[data-kind="condition"]').innerText(), /Condition/)
    assert.match(await page.locator('#flow li[data-kind="start"]').innerText(), /Start/)
  })
  await check("the line runs from each step into the next, and not past the last", async () => {
    const geometry = await page.evaluate(() => {
      const lines = [...document.querySelectorAll("#flow li > span[aria-hidden='true']:not([data-kind])")]
      const marks = [...document.querySelectorAll("#flow li > span[data-kind]")]
      return lines.map((el, i) => ({
        shown: getComputedStyle(el).display !== "none",
        width: parseFloat(getComputedStyle(el).borderInlineStartWidth),
        top: el.getBoundingClientRect().top,
        bottom: el.getBoundingClientRect().bottom,
        mark: marks[i].getBoundingClientRect().top,
      }))
    })
    assert.equal(geometry.length, 4)
    assert.ok(geometry[3].bottom <= geometry[3].mark + 1, "the last step has a line after it")
    for (const [i, g] of geometry.entries()) {
      if (!g.shown) continue
      assert.ok(g.width > 0, `line ${i} has no border`)
      if (i < 3) assert.ok(g.bottom - g.top > 0, `line ${i} has no height`)
      if (i > 0) {
        assert.ok(geometry[i - 1].bottom >= g.top, `line ${i} does not join the line above it`)
        assert.ok(g.top <= g.mark + 1, `line ${i} starts below its own step`)
      }
    }
  })
  await check("the link is beside the line into its step", async () => {
    const step = page.locator("#flow li").nth(2)
    const link = await step.locator("span").filter({ hasText: "yes" }).boundingBox()
    const line = await step.locator('span[aria-hidden="true"]').first().boundingBox()
    assert.ok(link.x > line.x, "the link is not to the right of the line")
    assert.ok(line.y <= link.y && link.y < line.y + line.height, "the link is not on the line's height")
  })

  await check("forced colors and print keep the outlines and lines", async () => {
    await page.emulateMedia({ forcedColors: "active" })
    assert.equal(await page.evaluate(() => matchMedia("(forced-colors: active)").matches), true)
    assert.deepEqual((await outlines(page)).map(m => m.style), ["solid", "dashed", "solid", "double"])
    await page.emulateMedia({ media: "print", forcedColors: "none" })
    assert.deepEqual((await outlines(page)).map(m => m.style), ["solid", "dashed", "solid", "double"])
    await page.emulateMedia({ media: "screen" })
  })
  await check("right-to-left puts the marks on the right", async () => {
    await page.evaluate(() => { document.documentElement.dir = "rtl" })
    const side = await page.evaluate(() => {
      const li = document.querySelector('#flow li[data-kind="start"]')
      const mark = li.querySelector('[data-kind="start"][aria-hidden="true"]').getBoundingClientRect()
      const body = li.querySelector("div").getBoundingClientRect()
      return { mark: mark.x, body: body.x }
    })
    assert.ok(side.mark > side.body, `the mark is at ${side.mark}, the text at ${side.body}`)
    await page.evaluate(() => { document.documentElement.dir = "ltr" })
  })
  await wide.context.close()

  const narrow = await open(320)
  await check("a long label wraps at 320 px and the page does not scroll sideways", async () => {
    await narrow.page.locator("#flow").waitFor()
    assert.ok(await narrow.page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "the page scrolls sideways")
    const wrapped = await narrow.page.evaluate(() => {
      const label = document.querySelector('#flow li[data-kind="start"] strong')
      return { height: label.getBoundingClientRect().height, font: parseFloat(getComputedStyle(label).fontSize), overflow: label.scrollWidth - label.clientWidth }
    })
    assert.ok(wrapped.height > wrapped.font * 1.5, `the label is ${wrapped.height}px tall, so it did not wrap`)
    assert.ok(wrapped.overflow <= 0, "the label is wider than its column")
  })
  await narrow.context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("FlowSteps checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
