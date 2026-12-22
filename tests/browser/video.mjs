// Checks the Video and Embed widgets in Chromium: the native player, the facade that
// makes no third-party request before play, focus after play, modifier clicks, a hostile
// ID, the aspect boxes, and the frame-src directive the embed needs. Third-party requests
// are routed by Playwright, so nothing leaves the machine.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-video-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./video"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, webm, captions, poster] = await Promise.all([
  readFile(wasm),
  readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")),
  readFile(new URL("../../public/video/sample.webm", import.meta.url)),
  readFile(new URL("../../public/video/sample.en.vtt", import.meta.url)),
  readFile(new URL("../../public/video/sample.jpg", import.meta.url)),
])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Video</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec], "/video/sample.webm": ["video/webm", webm], "/video/sample.en.vtt": ["text/vtt", captions], "/video/sample.jpg": ["image/jpeg", poster] }
// The policy is the framework's default with the one directive the embed needs. The page
// without frame=off has it; ?frame=off leaves it out, to show that the player is refused.
const policy = frames => "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; media-src 'self'; img-src 'self'" +
  (frames ? "; frame-src https://www.youtube-nocookie.com https://player.vimeo.com" : "")
const server = createServer((req, res) => {
  const url = new URL(req.url, "http://127.0.0.1")
  const [type, body] = files[url.pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy(url.searchParams.get("frame") !== "off") })
  res.end(body)
})
// In some browsers a new tab, such as the one a ctrl-click opens, is not routed by the context, and the
// browser also opens connections of its own (preconnects, background services). Every
// such connection goes through this proxy, which refuses it and records the host, so
// nothing reaches the network and the test can see what tried.
const escapes = []
const proxy = createServer((req, res) => {
  escapes.push(new URL(req.url, "http://proxy").host || req.url)
  res.writeHead(502)
  res.end()
})
proxy.on("connect", (req, socket) => {
  escapes.push(req.url)
  socket.end("HTTP/1.1 502 Bad Gateway\r\n\r\n")
})
const browser = await (async () => {
  proxy.listen(0, "127.0.0.1")
  await once(proxy, "listening")
  return chromium.launch({ executablePath: process.env.CHROMIUM_PATH, proxy: { server: "http://127.0.0.1:" + proxy.address().port, bypass: "127.0.0.1" } })
})()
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
  // open loads the fixture with its own context and routes every other origin, recording
  // what the page asks of it. Provider pages answer with a stub, so no network is used.
  async function open(width, path = "/", sink = errors) {
    const context = await browser.newContext({ viewport: { width, height: 800 } })
    const external = []
    await context.route(/.*/, async route => {
      const url = route.request().url()
      if (url.startsWith(origin)) return route.continue()
      external.push(url)
      return route.fulfill({ status: 200, contentType: "text/html", body: "<!doctype html><title>stub</title>" })
    })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => sink.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) sink.push(msg.text())
    })
    await page.goto(origin + path)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page, external }
  }
  const focusedTag = page => page.evaluate(() => document.activeElement.tagName)

  const wide = await open(1280)
  const { page, external } = wide
  await check("no third-party request before play", async () => {
    await page.locator("#tube-play").waitFor()
    assert.equal(await page.locator("iframe").count(), 0, "an iframe is on the page before play")
    assert.deepEqual(external, [], "third-party requests before play")
    assert.deepEqual(escapes.filter(host => /youtube|vimeo/.test(host)), [], "the proxy saw the provider before play")
    assert.equal(await page.locator("#tube-play").getAttribute("href"), "https://www.youtube.com/watch?v=jNQXAC9IVRw&t=42s")
    assert.equal(await page.getByRole("link", { name: "Play Me at the zoo, from YouTube", exact: true }).count(), 1)
  })
  await check("the play mark shows above the poster", async () => {
    await page.locator("#tube-play").scrollIntoViewIfNeeded()
    await page.waitForFunction(() => document.querySelector("#tube-play img").naturalWidth > 0)
    assert.equal(await page.locator("#tube-play").evaluate(el => {
      const box = el.getBoundingClientRect()
      return document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2).textContent
    }), "\u25b6")
  })
  await check("press swaps in the player and moves focus into it", async () => {
    await page.locator("#tube-play").click()
    const frame = page.locator("#tube iframe")
    await frame.waitFor()
    assert.equal(await frame.getAttribute("src"), "https://www.youtube-nocookie.com/embed/jNQXAC9IVRw?autoplay=1&start=42")
    assert.equal(await frame.getAttribute("title"), "Me at the zoo")
    assert.equal(await frame.getAttribute("allow"), "autoplay; fullscreen; picture-in-picture; encrypted-media")
    assert.equal(await frame.getAttribute("referrerpolicy"), "strict-origin-when-cross-origin")
    assert.notEqual(await frame.getAttribute("allowfullscreen"), null)
    assert.equal(await page.locator("#tube-play").count(), 0, "the link is still there")
    assert.equal(await focusedTag(page), "IFRAME")
    assert.equal(await page.locator("#played").innerText(), "played")
    assert.ok(external.some(url => url.startsWith("https://www.youtube-nocookie.com/embed/jNQXAC9IVRw")), "the player was not requested")
  })
  await check("ctrl-click and middle click open the watch page and keep the facade", async () => {
    // Chrome sends the new tab's request to the proxy, and the headless shell to the
    // context's route.
    const watched = () => escapes.filter(host => host === "vimeo.com:443").length + external.filter(url => url === "https://vimeo.com/76979871").length
    for (const options of [{ modifiers: ["Control"] }, { button: "middle" }]) {
      const tab = wide.context.waitForEvent("page")
      const reached = waitForMore("the watch page", watched)
      await page.locator("#vim-play").click(options)
      const popup = await tab
      assert.ok(await reached, "the browser did not ask for the watch page")
      await popup.close()
      assert.equal(await page.locator("#vim iframe").count(), 0, JSON.stringify(options) + " started the player")
    }
  })
  await check("a hostile ID gives a disabled state and no player", async () => {
    const bad = page.locator("#bad")
    assert.equal(await bad.locator("iframe, a").count(), 0)
    assert.equal(await bad.locator("[data-state]").getAttribute("data-state"), "unavailable")
    assert.equal(await page.locator('#main img[src="x"]').count(), 0)
    assert.match(await bad.innerText(), /This video cannot be shown/)
  })
  await check("Muted starts a client-rendered video without sound", async () => {
    const muted = await page.evaluate(() => ["clip-1", "clip-16"].map(id => document.getElementById(id + "-media").muted))
    assert.deepEqual(muted, [true, false])
  })
  await check("aspect boxes at 1280", async () => {
    await assertAspects(page, 800)
  })

  const phone = await open(390)
  await check("aspect boxes at 390 and no sideways scroll", async () => {
    await assertAspects(phone.page, 800)
    assert.ok(await phone.page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "the page scrolls sideways")
  })
  await phone.page.close()

  // Without the frame-src directive the browser refuses the player, which is why the
  // documentation tells the application to add it.
  const bare = await open(1280, "/?frame=off", [])
  await check("the player is refused without frame-src", async () => {
    const refused = bare.page.waitForEvent("console", m => m.type() === "error" && /frame/i.test(m.text()))
    await bare.page.locator("#tube-play").click()
    assert.match((await refused).text(), /frame|Frame/)
  })
  await bare.page.close()

  const unexpected = errors.filter(e => !e.includes("is not a valid YouTube video ID"))
  assert.deepEqual(unexpected, [], "browser errors")
  console.log("Video and embed checks passed")
} finally {
  server.closeAllConnections()
  proxy.closeAllConnections()
  server.close()
  proxy.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}

// waitForMore resolves once count has grown past what it is now.
function waitForMore(what, count) {
  const before = count()
  return new Promise((resolve, reject) => {
    const poll = setInterval(() => {
      if (count() <= before) return
      clearInterval(poll)
      clearTimeout(timer)
      resolve(true)
    }, 50)
    const timer = setTimeout(() => {
      clearInterval(poll)
      reject(new Error("no request for " + what))
    }, 8000)
  })
}

// assertAspects measures the four video frames and the vertical embed frame.
async function assertAspects(page, viewportHeight) {
  const want = { "clip-16": 16 / 9, "clip-9": 9 / 16, "clip-1": 1, "clip-43": 4 / 3, "vim": 9 / 16 }
  for (const [id, ratio] of Object.entries(want)) {
    const { width, height, aspect } = await page.locator(`#${id} > [data-aspect]`).evaluate(el => {
      const box = el.getBoundingClientRect()
      return { width: box.width, height: box.height, aspect: el.dataset.aspect }
    })
    assert.ok(Math.abs(width / height - ratio) < 0.02, `${id} (${aspect}) is ${width}x${height}, want ratio ${ratio.toFixed(3)}`)
    if (aspect === "9x16") assert.ok(height <= viewportHeight * 0.7 + 1, `${id} is ${height}px tall, want at most 70vh`)
  }
  // The video fills the frame inside its border.
  const fill = await page.evaluate(() => {
    const frame = document.querySelector("#clip-16 > [data-aspect]"), video = document.querySelector("#clip-16-media")
    return { width: video.getBoundingClientRect().width - frame.clientWidth, height: video.getBoundingClientRect().height - frame.clientHeight }
  })
  assert.ok(Math.abs(fill.width) < 1 && Math.abs(fill.height) < 1, "the video does not fill its frame: " + JSON.stringify(fill))
}
