// Checks the lightbox where only a browser can prove it: pictures fit whole at
// every ratio and width, the viewer fills the window, keys, swipes, focus,
// preloading, new-tab clicks and accessibility.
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
const dir = await mkdtemp(join(tmpdir(), "widget-lightbox-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./lightbox"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(require.resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Lightbox</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }

// Tall pictures are 600 by 1200 and wide ones 1600 by 800; thumbnails keep the ratio.
const requests = new Map()
function picture(path) {
  const name = path.split("/").pop().replace(".svg", "")
  const tall = name.startsWith("tall")
  const [w, h] = path.startsWith("/thumb/") ? (tall ? [60, 120] : [120, 60]) : (tall ? [600, 1200] : [1600, 800])
  const fill = tall ? "#3b6ea5" : "#b5573b"
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}"><rect width="${w}" height="${h}" fill="${fill}"/></svg>`
}
const server = createServer((req, res) => {
  const path = new URL(req.url, "http://127.0.0.1").pathname
  if (path.startsWith("/full/") || path.startsWith("/thumb/")) {
    requests.set(path, (requests.get(path) ?? 0) + 1)
    res.writeHead(200, { "Content-Type": "image/svg+xml", "Cache-Control": "no-store" })
    res.end(picture(path))
    return
  }
  const [type, body] = files[path] || ["text/html", page0]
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

  // open starts a fresh window of the given width on the article, or on the
  // one-picture route, and waits for the client.
  async function open(width, hash = "", options = {}) {
    requests.clear()
    const context = await browser.newContext({ viewport: { width, height: 800 }, hasTouch: true, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/" + hash)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page }
  }
  const countOf = prefix => [...requests].filter(([path]) => path.startsWith(prefix)).reduce((sum, [, n]) => sum + n, 0)
  // swipe drags one finger from (x0, y0) to (x1, y1) with touch input, which
  // reaches the viewer as pointer events of type touch.
  const swipe = async (cdp, x0, y0, x1, y1) => {
    await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x: x0, y: y0 }] })
    for (let i = 1; i <= 8; i++) await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x: x0 + ((x1 - x0) * i) / 8, y: y0 + ((y1 - y0) * i) / 8 }] })
    await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] })
  }
  const viewer = page => page.locator('[role="dialog"]')
  const shown = page => page.locator('[role="dialog"] figure img:not([hidden])')
  const counter = page => page.locator('[role="status"]')
  const focused = page => page.evaluate(() => document.activeElement?.id ?? "")

  // loaded waits until the viewer shows the full picture at its natural size.
  async function loaded(page, src) {
    await page.waitForFunction(s => {
      const img = document.querySelector('[role="dialog"] figure img:not([hidden])')
      return img && img.getAttribute("src") === s && img.complete && img.naturalWidth > 0
    }, src)
  }

  // Each check opens its own window so the request counts start at zero.
  {
    const { context, page } = await open(1280)
    await check("the picture is not requested before the viewer opens", async () => {
      assert.equal(countOf("/full/"), 0, "full-size requests before opening")
      assert.equal(await viewer(page).count(), 0)
      assert.equal(await page.locator('a[aria-haspopup="dialog"]').count(), 4, "triggers in the banner, the prose and the gallery")
    })
    await page.locator("#cover-link").click()
    await loaded(page, "/full/tall-a.svg")
    await check("the full size loads once the viewer opens", async () => {
      assert.ok(countOf("/full/tall-a") >= 1)
      assert.equal(countOf("/full/wide-b"), 0, "a picture two steps away loaded before it was opened")
    })
    await context.close()
  }

  for (const width of [390, 1280]) {
    const { context, page } = await open(width)
    for (const [trigger, src, ratio] of [["#cover-link", "/full/tall-a.svg", "tall"], ["#prose-link", "/full/wide-a.svg", "wide"]]) {
      await check(`${ratio} picture fits whole at ${width}px`, async () => {
        await page.locator(trigger).click()
        await loaded(page, src)
        const box = await shown(page).evaluate(img => {
          const r = img.getBoundingClientRect()
          return { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height, nw: img.naturalWidth, nh: img.naturalHeight, vw: innerWidth, vh: innerHeight }
        })
        assert.ok(box.left >= 0 && box.top >= 0 && box.right <= box.vw + 0.5 && box.bottom <= box.vh + 0.5, `picture ${JSON.stringify(box)} leaves the window`)
        assert.ok(Math.abs(box.width / box.height - box.nw / box.nh) < 0.01, `picture is cropped or stretched: ${JSON.stringify(box)}`)
        assert.ok(box.width <= box.nw + 0.5 && box.height <= box.nh + 0.5, `picture is enlarged past its natural size: ${JSON.stringify(box)}`)
        const cover = await viewer(page).evaluate(el => {
          const r = el.getBoundingClientRect()
          return { left: r.left, top: r.top, width: r.width, height: r.height, vw: innerWidth, vh: innerHeight }
        })
        assert.deepEqual([cover.left, cover.top, cover.width, cover.height], [0, 0, cover.vw, cover.vh], "viewer does not cover the window")
        await page.keyboard.press("Escape")
        await viewer(page).waitFor({ state: "detached" })
      })
    }
    await context.close()
  }

  {
    const { context, page } = await open(390)
    await page.locator("#cover-link").click()
    await loaded(page, "/full/tall-a.svg")
    await check("keys step, jump to the ends and close", async () => {
      await counter(page).filter({ hasText: "Image 1 of 4" }).waitFor()
      await page.keyboard.press("ArrowRight")
      await counter(page).filter({ hasText: "Image 2 of 4" }).waitFor()
      await page.keyboard.press("End")
      await counter(page).filter({ hasText: "Image 4 of 4" }).waitFor()
      // Without Loop the last picture stays put: the counter must not wrap.
      await page.keyboard.press("ArrowRight")
      await page.waitForTimeout(150)
      assert.match(await counter(page).textContent(), /Image 4 of 4/)
      await page.keyboard.press("Home")
      await counter(page).filter({ hasText: "Image 1 of 4" }).waitFor()
      await page.keyboard.press("ArrowLeft")
      await page.waitForTimeout(150)
      assert.match(await counter(page).textContent(), /Image 1 of 4/)
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
      assert.equal(await focused(page), "cover-link", "focus did not return to the opening trigger")
    })
    await check("a press outside the picture closes and returns focus to its trigger", async () => {
      await page.locator("#prose-link").click()
      await loaded(page, "/full/wide-a.svg")
      const spot = await page.evaluate(() => {
        const img = document.querySelector('[role="dialog"] figure img:not([hidden])').getBoundingClientRect()
        const inside = (x, y) => x >= img.left && x <= img.right && y >= img.top && y <= img.bottom
        for (const [x, y] of [[4, innerHeight / 2], [innerWidth - 4, innerHeight / 2], [innerWidth / 2, innerHeight - 4], [innerWidth / 2, 4]]) {
          const el = document.elementFromPoint(x, y)
          if (!inside(x, y) && el && el.closest('[role="dialog"]') && !el.closest("button, img, figcaption, [role='status']")) return [x, y]
        }
        return null
      })
      assert.ok(spot, "no empty point of the viewer to press")
      await page.mouse.click(spot[0], spot[1])
      await viewer(page).waitFor({ state: "detached" })
      assert.equal(await focused(page), "prose-link")
    })
    await check("a swipe turns the page and a vertical drag does not", async () => {
      await page.locator("#cover-link").click()
      await loaded(page, "/full/tall-a.svg")
      assert.match(await viewer(page).evaluate(el => getComputedStyle(el).touchAction), /pan-y/)
      const cdp = await context.newCDPSession(page)
      const mid = await shown(page).evaluate(img => { const r = img.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2] })
      await swipe(cdp, mid[0] + 60, mid[1], mid[0] - 60, mid[1] + 4)
      await counter(page).filter({ hasText: "Image 2 of 4" }).waitFor()
      await swipe(cdp, mid[0], mid[1], mid[0], mid[1] + 120)
      await page.waitForTimeout(200)
      assert.match(await counter(page).textContent(), /Image 2 of 4/, "a vertical drag turned the page")
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
    })
    await check("the viewer passes accessibility rules with a picture open", async () => {
      await page.locator("#prose-link").click()
      await loaded(page, "/full/wide-a.svg")
      // The viewer fades in: axe would read a colour halfway through.
      await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
      await page.addScriptTag({ content: axe })
      const failures = await page.evaluate(async () => {
        const result = await axe.run(document, { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] } })
        return result.violations.map(v => [v.id, v.nodes.length, v.nodes[0].target, v.nodes[0].failureSummary])
      })
      assert.deepEqual(failures, [], "accessibility")
    })
    await context.close()
  }

  {
    const { context, page } = await open(1280)
    await check("preloading loads the neighbours once the current picture has", async () => {
      await page.locator("#prose-link").click()
      await loaded(page, "/full/wide-a.svg")
      await page.waitForFunction(() => document.querySelectorAll('[role="dialog"] img[hidden]').length >= 3)
      await page.waitForTimeout(300)
      assert.ok(countOf("/full/tall-a") >= 1, "the first picture, a neighbour of the second, was not preloaded")
      assert.ok(countOf("/full/tall-b") >= 1, "the third picture, a neighbour of the second, was not preloaded")
      assert.equal(countOf("/full/wide-b"), 0, "the fourth picture is two steps away and should not load yet")
      await page.keyboard.press("ArrowRight")
      await loaded(page, "/full/tall-b.svg")
      await page.waitForTimeout(300)
      assert.ok(countOf("/full/wide-b") >= 1, "the fourth picture was not preloaded from the third")
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
    })
    await context.close()
  }

  {
    const { context, page } = await open(1280)
    await check("ctrl and middle clicks open the picture in a new tab and keep the viewer shut", async () => {
      const opened = context.waitForEvent("page")
      await page.locator("#cover-link").click({ modifiers: ["Control"] })
      const tab = await opened
      assert.match(tab.url(), /\/full\/tall-a\.svg$/)
      await tab.close()
      const middle = context.waitForEvent("page")
      await page.locator("#gallery-link-2").click({ button: "middle" })
      assert.match((await middle).url(), /\/full\/tall-b\.svg$/)
      assert.equal(await viewer(page).count(), 0, "a modified click opened the viewer")
    })
    await context.close()
  }

  {
    const { context, page } = await open(390, "#/one")
    await check("one picture has no previous, next or counter", async () => {
      await page.locator("#single-link").click()
      await viewer(page).waitFor()
      assert.equal(await page.locator('[role="dialog"] button[aria-label="Next image"]').count(), 0)
      assert.equal(await page.locator('[role="dialog"] button[aria-label="Previous image"]').count(), 0)
      assert.equal(await counter(page).count(), 0)
      await page.keyboard.press("Escape")
    })
    await context.close()
  }

  {
    const { context, page } = await open(390)
    await check("right-to-left mirrors the arrow keys and the swipe", async () => {
      await page.locator("#to-arabic").click()
      await page.waitForFunction(() => document.documentElement.dir === "rtl")
      await page.locator("#cover-link").click()
      await loaded(page, "/full/tall-a.svg")
      // The browser mirrors both characters, so the code must not swap them.
      assert.deepEqual(await viewer(page).locator("button").allInnerTexts(), ["\u00d7", "\u2039", "\u203a"])
      const cdp = await context.newCDPSession(page)
      await page.keyboard.press("ArrowLeft")
      await counter(page).filter({ hasText: /\b2\b.*\b4\b/ }).waitFor()
      await page.keyboard.press("ArrowRight")
      await counter(page).filter({ hasText: /\b1\b.*\b4\b/ }).waitFor()
      await page.keyboard.press("ArrowLeft")
      await counter(page).filter({ hasText: /\b2\b.*\b4\b/ }).waitFor()
      // A finger moving right reaches the next picture in a right-to-left layout.
      await loaded(page, "/full/wide-a.svg")
      const mid = await shown(page).evaluate(img => { const r = img.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2] })
      await swipe(cdp, mid[0] - 60, mid[1], mid[0] + 60, mid[1])
      await counter(page).filter({ hasText: /\b3\b.*\b4\b/ }).waitFor()
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
    })
    await context.close()
  }
  {
    const { context, page } = await open(390, "", { isMobile: true })
    await page.locator("#cover-link").click()
    await loaded(page, "/full/tall-a.svg")
    await check("focus stays inside the viewer while Tab cycles", async () => {
      for (let i = 0; i < 8; i++) {
        await page.keyboard.press("Tab")
        assert.ok(await page.evaluate(() => !!document.activeElement.closest('[role="dialog"]')), `focus left the viewer on Tab ${i + 1}`)
      }
      await page.keyboard.press("Escape")
      await viewer(page).waitFor({ state: "detached" })
    })
    await page.locator("#cover-link").click()
    await loaded(page, "/full/tall-a.svg")
    await check("the viewer's buttons are finger-sized on a phone", async () => {
      for (const name of ["Close image viewer", "Previous image", "Next image"]) {
        const box = await page.locator(`[role="dialog"] button[aria-label="${name}"]`).boundingBox()
        assert.ok(box && box.width >= 43.5 && box.height >= 43.5, `${name} is ${box?.width}x${box?.height}, want at least 44 by 44`)
      }
    })
    await context.close()
  }
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}

console.log("Lightbox checks passed")
