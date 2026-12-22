// Checks pictures where only a browser can prove it: gallery thumbnails are
// cropped and not stretched, two galleries pass the landmark rules, and pictures
// from the device show, keep their place, fail in words and leave no URL behind.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { createRequire } from "node:module"
import { chromium } from "playwright"

const require = createRequire(import.meta.url)
const dir = await mkdtemp(join(tmpdir(), "widget-images-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./images"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(require.resolve("axe-core/axe.min.js"), "utf8")])

// The page counts the preview URLs that are alive, and hands out the stored
// pictures. While window.gate is set, a picture waits for it.
function setup() {
  const make = URL.createObjectURL.bind(URL), drop = URL.revokeObjectURL.bind(URL)
  window.live = new Set()
  window.made = 0
  window.opened = []
  window.gate = null
  URL.createObjectURL = blob => { const url = make(blob); live.add(url); made++; return url }
  URL.revokeObjectURL = url => { live.delete(url); drop(url) }
  window.pictureBlob = name => {
    if (name === "bad") return new Blob(["not a picture"], { type: "image/png" })
    const [w, h] = name === "wide" ? [800, 400] : [600, 900]
    const hue = { "full-0": 20, "full-1": 90, "full-2": 200, wide: 260 }[name] ?? 320
    return new Blob([`<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}"><rect width="100%" height="100%" fill="hsl(${hue} 45% 55%)"/><circle cx="50%" cy="50%" r="150" fill="white"/></svg>`], { type: "image/svg+xml" })
  }
  window.openPicture = async name => {
    opened.push(name)
    await window.gate
    if (name === "full-3") throw "this picture is damaged"
    return pictureBlob(name)
  }
}
const page0 = `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Images</title><div id="app"></div><script src="/setup.js"></script><script src="/exec.js"></script><script src="/start.js"></script>`
const files = {
  "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec], "/setup.js": ["text/javascript", `(${setup})()`],
  "/start.js": ["text/javascript", 'const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))'],
  "/full/tall.svg": ["image/svg+xml", '<svg xmlns="http://www.w3.org/2000/svg" width="600" height="1200"><rect width="600" height="1200" fill="#3b6ea5"/><circle cx="300" cy="600" r="200" fill="white"/></svg>'],
  "/full/wide.svg": ["image/svg+xml", '<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="800"><rect width="1600" height="800" fill="#b5573b"/><circle cx="800" cy="400" r="200" fill="white"/></svg>'],
}
const server = createServer((req, res) => {
  const path = new URL(req.url, "http://127.0.0.1").pathname
  if (path === "/missing.svg") {
    res.writeHead(404)
    res.end()
    return
  }
  const [type, body] = files[path] || ["text/html", page0]
  // The policy app.WithImagePreviews() asks for: blob: pictures and no more.
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' blob:" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []
const shots = process.env.SCREENSHOTS

async function check(name, run) {
  try {
    await run()
    assert.deepEqual(errors, [], "console")
  } catch (e) {
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port

  async function open(width, hash = "") {
    const context = await browser.newContext({ viewport: { width, height: 800 }, bypassCSP: false })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.location().url.endsWith("/missing.svg")) return
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/" + hash)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page }
  }
  const settled = page => page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
  async function axeRun(page) {
    await settled(page)
    // The policy blocks an inline script, so axe is evaluated in the page.
    await page.evaluate(axe)
    return page.evaluate(async () => {
      const result = await axe.run(document, { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] } })
      return result.violations.map(v => [v.id, v.nodes.map(n => n.target.join(" ")), v.nodes[0].failureSummary])
    })
  }
  const viewer = page => page.locator('[role="dialog"]')
  // loaded waits until the viewer shows a device picture that has been decoded.
  const loaded = page => page.waitForFunction(() => {
    const img = document.querySelector('[role="dialog"] figure img:not([hidden])')
    return img && img.src.startsWith("blob:") && img.complete && img.naturalWidth === 600
  })
  const caption = (page, text) => page.locator('[role="dialog"] figcaption').filter({ hasText: text }).waitFor()
  const live = page => page.evaluate(() => window.live.size)
  const opened = page => page.evaluate(() => window.opened.splice(0))

  for (const width of [375, 1280]) {
    const { context, page } = await open(width)
    await check(`thumbnails are cropped or whole, never stretched, at ${width}px`, async () => {
      await page.locator("#first [role='img']:not([hidden])").filter({ hasText: "could not be loaded" }).waitFor()
      const fits = id => page.locator(`#${id} img`).evaluateAll(els => els.map(el => getComputedStyle(el).objectFit))
      assert.deepEqual(await fits("first"), ["cover", "cover", "cover"])
      assert.deepEqual(await fits("second"), ["contain", "contain"])
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
    })
    await check(`two unnamed galleries pass axe at ${width}px`, async () => {
      assert.equal(await page.locator('[role="group"][aria-label="Image gallery"]').count(), 2)
      assert.equal(await page.locator('[role="region"]').count(), 0)
      assert.deepEqual(await axeRun(page), [])
    })
    if (shots) await page.screenshot({ path: join(shots, `galleries-${width}.png`), fullPage: true })
    await context.close()
  }

  for (const width of [375, 1280]) {
    const { context, page } = await open(width, "#/device")
    const boxes = () => page.evaluate(() => ["natural", "crop", "receipts-thumb-0"].map(id => { const r = document.getElementById(id).getBoundingClientRect(); return [Math.round(r.width), Math.round(r.height)] }))
    await check(`a picture from the device keeps its place at ${width}px`, async () => {
      assert.equal(await page.locator("svg#natural[role=img][aria-label=Receipt]").count(), 1)
      assert.equal(await page.locator("#natural").getAttribute("aria-busy"), "true")
      const before = await boxes()
      assert.ok(before.every(([w, h]) => w > 100 && h > 50), JSON.stringify(before))
      if (shots) await page.screenshot({ path: join(shots, `waiting-${width}.png`), fullPage: true })
      await page.locator("#choose").click()
      await page.waitForFunction(() => ["natural", "crop"].every(id => document.getElementById(id).naturalWidth === 800))
      await page.waitForFunction(() => [...document.querySelectorAll("#receipts img")].filter(img => img.naturalWidth === 800).length === 4)
      assert.deepEqual(await boxes(), before, "the page moved when the picture arrived")
      assert.equal(await page.locator("#natural").getAttribute("aria-busy"), null)
      assert.equal(await page.locator("#receipts img").first().evaluate(el => getComputedStyle(el).objectFit), "cover")
      assert.equal(await live(page), 1)
      assert.deepEqual(await opened(page), [], "a picture was read before its viewer opened")
    })
    await check(`device pictures pass axe at ${width}px`, async () => assert.deepEqual(await axeRun(page), []))
    if (shots) for (const theme of ["dark", "contrast", "light"]) {
      await page.evaluate(theme => setTheme(theme), theme)
      await settled(page)
      await page.screenshot({ path: join(shots, `device-${theme}-${width}.png`), fullPage: true })
    }
    await context.close()
  }

  {
    const { context, page } = await open(1280, "#/device")
    await page.locator("#choose").click()
    await check("another file replaces the picture and its URL", async () => {
      await page.waitForFunction(() => document.getElementById("natural").naturalWidth === 800)
      await page.locator("#other").click()
      await page.waitForFunction(() => document.getElementById("natural").naturalWidth === 600)
      assert.equal(await live(page), 1)
    })
    await check("a file that is not a picture shows the failure text, and a good one brings the picture back", async () => {
      await page.locator("#bad").click()
      await page.waitForFunction(() => [...document.querySelectorAll("#receipts [role='img']")].filter(el => el.checkVisibility()).length === 4)
      assert.equal(await page.locator("#receipts img:visible").count(), 0)
      await page.locator("#choose").click()
      await page.waitForFunction(() => [...document.querySelectorAll("#receipts img")].filter(img => img.checkVisibility() && img.naturalWidth === 800).length === 4)
    })
    await check("the viewer reads the picture it shows, then its neighbours", async () => {
      await page.locator("#receipts-thumb-1").click()
      await loaded(page)
      await page.waitForFunction(() => window.live.size === 4)
      assert.deepEqual(await opened(page), ["full-1", "full-0", "full-2"])
      await settled(page)
      if (shots) await page.screenshot({ path: join(shots, "viewer-1280.png") })
      assert.deepEqual(await axeRun(page), [])
    })
    await check("a step keeps what is still near and releases the rest", async () => {
      await page.keyboard.press("ArrowRight")
      await caption(page, "day 3")
      await loaded(page)
      // Picture 4 is damaged, so it has no URL; picture 1 is two steps away.
      await page.waitForFunction(() => window.live.size === 3)
      await page.waitForFunction(() => window.opened.length === 1)
      assert.deepEqual(await opened(page), ["full-3"], "a picture that was still near was read again")
    })
    await check("a picture that cannot be read says so, and is tried again", async () => {
      await page.keyboard.press("ArrowRight")
      await caption(page, "day 4")
      await page.locator('[role="dialog"] figure p').filter({ hasText: "Image could not be loaded" }).waitFor()
      await page.waitForFunction(() => window.opened.length === 1)
      assert.deepEqual(await opened(page), ["full-3"])
      await settled(page)
      if (shots) await page.screenshot({ path: join(shots, "failed-1280.png") })
    })
    await check("closing the viewer revokes every URL it made", async () => {
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
      assert.equal(await live(page), 1, "only the application's own URL is left")
      assert.equal(await page.evaluate(() => document.activeElement.id), "receipts-thumb-1")
    })
    await context.close()
  }

  {
    const { context, page } = await open(375, "#/device")
    const hold = () => page.evaluate(() => { window.gate = new Promise(done => { window.letGo = () => { window.gate = null; done() } }) })
    // passed waits until the held pictures have reached the application.
    const letGo = made => page.evaluate(() => letGo()).then(() => page.waitForFunction(n => window.made >= n, made))
    await check("a picture that arrives after the viewer closed is dropped", async () => {
      await hold()
      await page.locator("#single").click()
      await page.locator('[role="dialog"] figure p').filter({ hasText: "Loading the picture" }).waitFor()
      await settled(page)
      if (shots) await page.screenshot({ path: join(shots, "loading-375.png") })
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
      await letGo(1)
      await page.waitForFunction(() => window.live.size === 0)
      assert.equal(await page.evaluate(() => document.activeElement.id), "single")
    })
    await check("a picture that arrives after the viewer moved on is dropped", async () => {
      const made = await page.evaluate(() => window.made)
      await opened(page)
      await hold()
      await page.locator("#receipts-thumb-0").click()
      await caption(page, "day 1")
      await page.waitForFunction(() => window.opened.length === 1)
      await page.keyboard.press("ArrowRight")
      await caption(page, "day 2")
      await page.keyboard.press("ArrowRight")
      await caption(page, "day 3")
      await page.waitForFunction(() => window.opened.length === 3)
      await letGo(made + 3)
      await loaded(page)
      // Pictures 2 and 3 are shown or near; picture 1 is not, and 4 is damaged.
      await page.waitForFunction(() => window.live.size === 2)
      await page.locator('[role="dialog"] figure img:not([hidden])').and(page.getByAltText("Receipt 3")).waitFor()
      await settled(page)
      if (shots) await page.screenshot({ path: join(shots, "viewer-375.png") })
    })
    await check("leaving the page with the viewer open leaves nothing behind", async () => {
      await page.evaluate(() => { location.hash = "#/" })
      await page.locator("#first").waitFor()
      await page.waitForFunction(() => window.live.size === 0)
    })
    await context.close()
  }

  {
    const { context, page } = await open(375, "#/device")
    await check("right to left", async () => {
      await page.locator("#choose").click()
      await page.locator("#to-arabic").click()
      await page.waitForFunction(() => document.documentElement.dir === "rtl")
      await page.waitForFunction(() => document.querySelector("#receipts img")?.naturalWidth === 800)
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
      if (shots) await page.screenshot({ path: join(shots, "device-ar-375.png"), fullPage: true })
      await page.locator("#receipts-thumb-0").click()
      await loaded(page)
      await page.keyboard.press("ArrowLeft")
      await caption(page, "day 2")
      await loaded(page)
      await settled(page)
      if (shots) await page.screenshot({ path: join(shots, "viewer-ar-375.png") })
    })
    await context.close()
  }
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}

console.log("Image checks passed")
