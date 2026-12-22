// Checks scroll-in motion: what is held back, when it is shown, and the order
// of a stagger. The client holds content back only when motion is allowed.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-reveal-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./reveal"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Reveal</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[req.url] || ["text/html", page0]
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
  async function open(options = {}) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return page
  }
  // The opacity a reader sees, and whether the client still holds the element back.
  const opacity = (page, id) => page.locator("#" + id).evaluate(el => getComputedStyle(el).opacity)
  const held = (page, id) => page.locator("#" + id).evaluate(el => el.getAttribute("data-motion-wait"))
  const scrollTo = (page, id) => page.locator("#" + id).evaluate(el => el.scrollIntoView())
  // Samples opacity each frame for ms milliseconds and returns the lowest value.
  const lowest = (page, id, ms) => page.locator("#" + id).evaluate((el, duration) => new Promise(resolve => {
    let min = 1
    const until = performance.now() + duration
    const frame = () => {
      min = Math.min(min, Number(getComputedStyle(el).opacity))
      if (performance.now() < until) requestAnimationFrame(frame)
      else resolve(min)
    }
    requestAnimationFrame(frame)
  }), ms)
  const settled = (page, id) => page.waitForFunction(sel => {
    const el = document.querySelector(sel)
    return el.getAnimations().length === 0 && el.getAttribute("data-motion-wait") !== "true"
  }, "#" + id)

  await check("below the fold waits, then plays and is left clean", async () => {
    const page = await open()
    assert.equal(await held(page, "below"), "true")
    assert.equal(await opacity(page, "below"), "0")
    assert.equal(await opacity(page, "above"), "1")
    await scrollTo(page, "below")
    await settled(page, "below")
    assert.equal(await opacity(page, "below"), "1")
    const inline = await page.locator("#below").evaluate(el => [el.style.opacity, el.style.transform])
    assert.deepEqual(inline, ["", ""])
    await page.context().close()
  })

  await check("above the fold never drops to opacity 0", async () => {
    const page = await open()
    assert.ok(await lowest(page, "above", 600) >= 1)
    assert.equal(await page.locator("#above").evaluate(el => el.getAnimations().length), 0)
    assert.equal(await held(page, "above"), null)
    await page.context().close()
  })

  await check("reduced motion never hides anything", async () => {
    const page = await open({ reducedMotion: "reduce" })
    assert.ok(await lowest(page, "below", 300) >= 1)
    await scrollTo(page, "below")
    assert.ok(await lowest(page, "below", 600) >= 1)
    await scrollTo(page, "stagger")
    assert.ok(await lowest(page, "c3", 600) >= 1)
    assert.equal(await held(page, "below"), null)
    await page.context().close()
  })

  await check("focus shows an unrevealed section at once", async () => {
    const page = await open()
    assert.equal(await opacity(page, "below"), "0")
    await page.locator("#below-action").focus()
    await page.waitForFunction(() => document.querySelector("#below").getAttribute("data-motion-wait") !== "true", null, { timeout: 1000 })
    assert.equal(await opacity(page, "below"), "1")
    // Focus shows it without playing the effect, so nothing runs afterwards.
    await page.waitForTimeout(400)
    assert.equal(await page.locator("#below").evaluate(el => el.getAnimations().length), 0)
    await page.context().close()
  })

  await check("a stagger plays the children in order", async () => {
    const page = await open()
    assert.equal(await held(page, "stagger"), null)
    assert.equal(await held(page, "c1"), "true")
    assert.equal(await opacity(page, "c1"), "0")
    await scrollTo(page, "stagger")
    await page.waitForFunction(() => document.getElementById("c3").getAnimations().length > 0, null, { timeout: 2000 })
    // Pause each child and read its opacity along its own timeline, so the
    // order does not depend on how quickly the frames run.
    const starts = await page.evaluate(() => {
      const ids = ["c0", "c1", "c2", "c3"]
      const animations = ids.map(id => document.getElementById(id).getAnimations()[0])
      animations.forEach(a => a.pause())
      const first = ids.map(() => Infinity)
      for (let t = 0; t <= 800; t += 2) {
        animations.forEach((a, i) => {
          a.currentTime = t
          if (first[i] === Infinity && Number(getComputedStyle(document.getElementById(ids[i])).opacity) > 0) first[i] = t
        })
      }
      return first
    })
    assert.ok(starts.every(Number.isFinite), "every child shows " + starts.join(","))
    for (let i = 1; i < starts.length; i++) assert.ok(starts[i - 1] < starts[i], "order " + starts.join(","))
    // Each step is one --fw-delay-stagger, whatever the easing.
    for (let i = 1; i < starts.length; i++) assert.ok(Math.abs(starts[i] - starts[i - 1] - 80) <= 6, "steps " + starts.join(","))
    await page.context().close()
  })

  await check("a grid staggers its cells, and print shows held content", async () => {
    const page = await open()
    const cell = id => page.locator("#" + id).evaluate(el => getComputedStyle(el.parentElement).opacity)
    assert.equal(await cell("g1"), "0")
    await page.emulateMedia({ media: "print" })
    assert.equal(await cell("g1"), "1")
    await page.emulateMedia({ media: "screen" })
    await scrollTo(page, "grid")
    await page.waitForFunction(() => ["g0", "g1", "g2"].every(id => document.getElementById(id).parentElement.getAnimations().length > 0), null, { timeout: 2000 })
    assert.equal(await page.locator("#grid > [data-motion-items]").evaluate(el => el.getAnimations().length), 0)
    await page.waitForFunction(() => ["g0", "g1", "g2"].every(id => getComputedStyle(document.getElementById(id).parentElement).opacity === "1"))
    await page.context().close()
  })

  await check("replay plays the mounted element again", async () => {
    const page = await open()
    await settled(page, "replay")
    await page.locator("#replay-button").click()
    await page.waitForFunction(() => document.querySelector("#replay").getAnimations().length > 0, null, { timeout: 1000 })
    await settled(page, "replay")
    assert.equal(await opacity(page, "replay"), "1")
    await page.context().close()
  })

  await check("nothing is held back before wasm starts", async () => {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 } })
    let release
    const gate = new Promise(resolve => { release = resolve })
    await context.route("**/app.wasm", async route => {
      await gate
      await route.continue()
    })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    await page.goto(origin)
    assert.equal(await page.locator("[data-motion-wait]").count(), 0)
    release()
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await context.close()
  })
} finally {
  await browser.close()
  server.close()
}
if (errors.length) throw new Error(errors.join("\n"))
console.log("reveal: ok")
