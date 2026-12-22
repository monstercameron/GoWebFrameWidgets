// Checks the sections of an Accordion as places on the page, in Chromium: that a page opened
// with a section in its address shows it open, under the sticky bar and focused, also after a
// client-side navigation, which scrolls to the top and focuses the page itself; that Reveal lands
// on the heading although another section closes above it or the page is still growing; that a
// #fragment link reaches the heading; that the arrow keys keep the focus clear of the bar; and that
// what is open follows the sections, not their positions, through a filter.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createRequire } from "node:module"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-accordion-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./accordion"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Accordion</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type })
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
  async function open(route, options = {}) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return page
  }
  // Waits until no animation runs and nothing has scrolled for ten frames.
  const settle = page => page.evaluate(() => new Promise(resolve => {
    let last = scrollY, still = 0
    const frame = () => {
      const quiet = scrollY === last && document.getAnimations().every(a => a.playState !== "running")
      still = quiet ? still + 1 : 0
      last = scrollY
      if (still > 10) resolve()
      else requestAnimationFrame(frame)
    }
    requestAnimationFrame(frame)
  }))
  // Where the section's button is: its distance under the sticky bar, whether it could
  // be scrolled further, whether it is open and has the focus.
  const place = (page, id) => page.evaluate(id => {
    const el = document.getElementById(id), rect = el.getBoundingClientRect()
    return { gap: rect.top - document.getElementById("bar").getBoundingClientRect().bottom, inView: rect.bottom <= innerHeight,
      atEnd: scrollY + innerHeight >= document.documentElement.scrollHeight - 1, open: el.getAttribute("aria-expanded"), focused: document.activeElement === el }
  }, id)
  async function landed(page, id, want = { open: "true", focused: true }) {
    await page.waitForFunction(id => document.getElementById(id), id)
    await settle(page)
    const at = await place(page, id)
    const text = id + ": " + JSON.stringify(at)
    assert.ok(at.gap >= 0 && at.inView, "the heading is hidden, " + text)
    assert.ok(at.gap <= 64 || at.atEnd, "the heading is not at the top, " + text)
    assert.equal(at.open, want.open, text)
    assert.equal(at.focused, want.focused, text)
  }
  const openIDs = page => page.locator("#open").textContent()

  for (const width of [375, 1280]) {
    const viewport = { width, height: 800 }
    await check(`a page opened at ?open=import shows the section, at ${width}px`, async () => {
      const page = await open("/help?open=import", { viewport })
      await landed(page, "import")
      assert.equal(await openIDs(page), "q1 import")
      assert.equal(await page.locator("#changes").textContent(), "0", "OnChangeIDs ran for a change by code")
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width, "sideways scroll")
      await page.context().close()
    })
    await check(`so does a client-side navigation to it, at ${width}px`, async () => {
      const page = await open("/", { viewport })
      await page.locator("#go").click()
      await landed(page, "import")
      await page.context().close()
    })
    await check(`Reveal lands on the heading while another section closes above it, at ${width}px`, async () => {
      const page = await open("/help", { viewport })
      await page.locator("#reveal-q3").click()
      await landed(page, "q3")
      assert.equal(await openIDs(page), "q3 q11")
      await page.locator("#reveal-import").click()
      await landed(page, "import")
      await page.context().close()
    })
  }
  await check("Reveal of the last section waits for the page to be long enough", async () => {
    const page = await open("/help?multiple=1", { viewport: { width: 375, height: 300 } })
    await page.locator("#reveal-q20").click()
    await landed(page, "q20")
    const at = await place(page, "q20")
    assert.ok(at.gap <= 64, "q20 is " + at.gap + "px under the bar")
    await page.context().close()
  })
  await check("the scroll is smooth, and not under reduced motion or without motion", async () => {
    // The number of different scroll positions between the click and the end.
    const steps = async (route, options) => {
      const page = await open(route, options)
      await page.evaluate(() => { window.seen = new Set(); addEventListener("scroll", () => seen.add(Math.round(scrollY))) })
      await page.locator("#reveal-import").click()
      await landed(page, "import")
      const n = await page.evaluate(() => seen.size)
      await page.context().close()
      return n
    }
    const smooth = await steps("/help", {}), reduced = await steps("/help", { reducedMotion: "reduce" }), none = await steps("/help?motion=none", {})
    assert.ok(smooth > 4, "smooth: " + smooth + " positions")
    assert.ok(reduced <= 2, "reduced motion: " + reduced + " positions")
    assert.ok(none <= 2, "MotionNone: " + none + " positions")
  })

  const page = await open("/help?multiple=1")
  await page.addScriptTag({ content: axeSource })
  await check("a disabled section is scrolled to and stays closed", async () => {
    await page.locator("#reveal-q17").click()
    await settle(page)
    const at = await place(page, "q17")
    assert.ok(at.gap >= 0 && at.inView && at.open === "false" && !at.focused, JSON.stringify(at))
  })
  await check("a link to #id reaches the heading clear of the bar", async () => {
    await page.locator("#link").click()
    await settle(page)
    const at = await place(page, "q8")
    assert.ok(at.gap >= 0 && at.gap <= 64, "q8 is " + at.gap + "px under the bar")
  })
  await check("the arrow keys, Home and End move the focus clear of the bar", async () => {
    await page.locator("#q8").focus()
    for (let i = 0; i < 5; i++) await page.keyboard.press("ArrowUp")
    await settle(page)
    let at = await place(page, "q3")
    assert.ok(at.focused && at.gap >= 0, JSON.stringify(at))
    await page.keyboard.press("End")
    assert.equal(await page.evaluate(() => document.activeElement.id), "q10")
    await page.keyboard.press("ArrowDown")
    assert.equal(await page.evaluate(() => document.activeElement.id), "q1", "the arrows wrap inside their accordion")
    await page.locator("#q16").focus()
    await page.keyboard.press("ArrowDown")
    assert.equal(await page.evaluate(() => document.activeElement.id), "q18", "the arrows pass a disabled section")
    await page.keyboard.press("Enter")
    assert.equal(await page.locator("#q18").getAttribute("aria-expanded"), "true")
    await page.keyboard.press("Space")
    assert.equal(await page.locator("#q18").getAttribute("aria-expanded"), "false")
    assert.equal(await page.locator("#changes").textContent(), "2")
  })
  await check("what is open follows the sections through a filter", async () => {
    await page.locator("#q12").click()
    assert.equal(await openIDs(page), "q1 q11 q12")
    await page.locator("#filter").click()
    await page.locator("#q12").waitFor({ state: "detached" })
    assert.equal(await page.locator("#import").getAttribute("aria-expanded"), "false", "a position was taken for a section")
    await page.locator("#import").click()
    assert.equal(await openIDs(page), "q1 q11 q12 import")
    await page.locator("#filter").click()
    await page.locator("#q12").waitFor()
    for (const [id, want] of [["q11", "true"], ["q12", "true"], ["import", "true"], ["q13", "false"]]) assert.equal(await page.locator("#" + id).getAttribute("aria-expanded"), want, id)
  })
  await check("a section that a filter hides can be revealed as the filter goes", async () => {
    await page.locator("#filter").click()
    await page.locator("#q12").waitFor({ state: "detached" })
    await page.locator("#unfilter-reveal").click()
    await landed(page, "q12")
  })
  await check("axe finds nothing, open and closed", async () => {
    const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  })
  assert.deepEqual(errors, [], "errors in the console")
  await check("an unknown ID is reported in development, once the page has settled", async () => {
    await page.locator("#reveal-nope").click()
    await page.waitForTimeout(100)
    const unknown = await open("/help?open=missing")
    await unknown.waitForTimeout(100)
    for (const id of ["nope", "missing"]) assert.equal(errors.filter(e => e.includes(`Reveal(\\"${id}\\")`) || e.includes(`Reveal("${id}")`)).length, 1, id + " in " + errors.join("\n"))
    assert.equal(errors.length, 2, errors.join("\n"))
    assert.equal(await unknown.evaluate(() => scrollY), 0)
  })
  if (process.env.SHOTS) {
    for (const width of [375, 1280]) for (const query of ["theme=light", "theme=dark", "theme=contrast", "theme=light&dir=rtl"]) {
      const shot = await open("/help?open=import&" + query, { viewport: { width, height: 800 } })
      await landed(shot, "import")
      await shot.screenshot({ path: join(process.env.SHOTS, width + "-" + query.replace(/\W+/g, "-") + ".png") })
      await shot.context().close()
    }
  }
  console.log("Accordion checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
