// Checks the scroll widgets in Chromium with the window and with a pane as the scroller.
// BackToTop: where it shows, where it moves the reader and focus, reduced motion, the
// offset above a bottom bar, and what the server's HTML holds before the client loads.
// SectionNav: which section is current, the last short section at the end, following a
// link, modifier clicks, the links before the client loads, and the row on a phone. Every
// request to another origin is refused, so nothing leaves the machine.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-scroll-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./scroll"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Scroll</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const section = (id, height) => `<section id="${id}" tabindex="-1" style="height:${height}px"><h2>${id}</h2></section>`
const staticWindow = '<!doctype html><html lang="en"><title>Static</title><nav aria-label="On this page"><a href="#summary">Summary</a> <a href="#findings">Findings</a> <a href="#notes">Notes</a></nav><main>' +
  section("summary", 1500) + section("findings", 1500) + section("notes", 50) + "</main>"
const staticPane = '<!doctype html><html lang="en"><title>Static</title><nav aria-label="On this page"><a href="#summary">Summary</a> <a href="#findings">Findings</a> <a href="#notes">Notes</a></nav><div id="pane" style="position:relative;height:100vh;overflow:auto">' +
  section("summary", 1500) + section("findings", 1500) + section("notes", 50) + "</div>"
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const url = new URL(req.url, "http://127.0.0.1")
  const statics = { "/static": url.search ? staticPane : staticWindow }
  const [type, body] = files[url.pathname] || (statics[url.pathname] ? ["text/html", statics[url.pathname]] : ["text/html", page0])
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port

  // open loads the fixture, window or pane, with its own context. JavaScript can be
  // turned off to see the server's HTML alone.
  async function open({ pane = false, reduced = false, js = true, width = 1280, path = "/" } = {}) {
    const context = await browser.newContext({ viewport: { width, height: 700 }, reducedMotion: reduced ? "reduce" : "no-preference", javaScriptEnabled: js })
    await context.route(/.*/, route => (route.request().url().startsWith(origin) ? route.continue() : route.abort()))
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + (path === "/" ? "/" + (pane ? "?scroller=pane" : "") : path + (pane ? "?pane" : "")))
    if (js) await page.waitForFunction(() => window.__FW_WASM_READY__)
    return { context, page }
  }
  // settle waits for two animation frames, so every intersection callback that the
  // last scroll caused has run before the page is asked about it.
  const settle = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
  const button = page => page.getByRole("button", { name: "Back to top", exact: true })
  // scrollTo moves the scroller that the page uses: the window, or the pane.
  const scrollTo = (page, pane, top) => page.evaluate(({ pane, top }) => {
    const el = pane ? document.getElementById("pane") : window
    el.scrollTo({ top, behavior: "instant" })
  }, { pane, top })
  const scrollOf = (page, pane) => page.evaluate(pane => (pane ? document.getElementById("pane").scrollTop : window.scrollY), pane)
  // focusedIsMark reports whether focus sits on the mark: an empty, zero-size element
  // that can be focused but is not in the tab order.
  // placeSection scrolls the section's top edge to the top of the scroller.
  const placeSection = (page, pane, id) => page.evaluate(({ pane, id }) => {
    const top = document.getElementById(id).getBoundingClientRect().top
    if (pane) {
      const box = document.getElementById("pane")
      box.scrollTop += top - box.getBoundingClientRect().top
    } else {
      window.scrollBy(0, top)
    }
  }, { pane, id })
  const scrollToEnd = (page, pane) => page.evaluate(pane => {
    if (pane) document.getElementById("pane").scrollTop = document.getElementById("pane").scrollHeight
    else window.scrollTo(0, document.documentElement.scrollHeight)
  }, pane)
  // currentSections lists the sections whose index link carries aria-current="location".
  const currentSections = page => page.evaluate(() =>
    [...document.querySelectorAll("nav[aria-label='On this page'] [data-section]")].filter(a => a.getAttribute("aria-current") === "location").map(a => a.dataset.section))
  const indexLink = (page, name) => page.getByRole("navigation", { name: "On this page" }).getByRole("link", { name, exact: true })
  // sectionTopInScroller is the distance from the scroller's top edge to the section,
  // less the scroll margin that the design gives a fragment target, which clears the top bar.
  const sectionTopInScroller = (page, pane, id) => page.evaluate(({ pane, id }) => {
    const el = document.getElementById(id)
    const top = el.getBoundingClientRect().top - (pane ? document.getElementById("pane").getBoundingClientRect().top : 0)
    return top - (parseFloat(getComputedStyle(el).scrollMarginTop) || 0)
  }, { pane, id })
  const focusedIsMark = page => page.evaluate(() => {
    const el = document.activeElement
    return el.getAttribute("tabindex") === "-1" && el.getBoundingClientRect().height === 0 && el.textContent === ""
  })

  for (const pane of [false, true]) {
    const name = pane ? "pane" : "window"
    await check(`${name}: shows only once the mark is far above the view`, async () => {
      const { page, context } = await open({ pane })
      assert.equal(await button(page).isVisible(), false, "shown at the top")
      assert.equal(await page.locator('[tabindex="0"]').count(), 0, "a tab stop was rendered in the mark")
      // The mark takes no space: the first content line starts where it does.
      assert.equal(await page.evaluate(pane => {
        const mark = document.querySelector((pane ? "#pane" : "#content") + " > div").getBoundingClientRect()
        return mark.height === 0 && mark.width === 0 && mark.top === document.querySelector("main button").getBoundingClientRect().top
      }, pane), true, "the mark takes space")
      await scrollTo(page, pane, 300)
      await settle(page)
      assert.equal(await button(page).isVisible(), false, "shown 300px down, inside the 320px band")
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      await context.close()
    })

    await check(`${name}: the button sits above the safe area and a bottom bar, and below overlays`, async () => {
      const { page, context } = await open({ pane })
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      const gap = () => page.evaluate(() => window.innerHeight - document.getElementById("top").getBoundingClientRect().bottom)
      assert.ok(Math.abs((await gap()) - 16) < 1, "the gap to the bottom edge is " + (await gap()))
      await page.evaluate(() => document.documentElement.style.setProperty("--w-bottom-bar-space", "64px"))
      assert.ok(Math.abs((await gap()) - 80) < 1, "the bottom bar offset is not applied")
      await page.evaluate(() => document.documentElement.style.removeProperty("--w-bottom-bar-space"))
      assert.equal(await button(page).evaluate(el => getComputedStyle(el).zIndex), "50", "the stacking layer is not the sticky layer")
      await context.close()
    })

    await check(`${name}: a press scrolls to the top and moves focus to the mark`, async () => {
      const { page, context } = await open({ pane })
      await scrollTo(page, pane, 600)
      await button(page).waitFor({ state: "visible" })
      await button(page).click()
      await page.waitForFunction(pane => (pane ? document.getElementById("pane").scrollTop : window.scrollY) === 0, pane)
      assert.ok(await focusedIsMark(page), "focus is not on the mark")
      await page.keyboard.press("Tab")
      assert.equal(await page.evaluate(() => document.activeElement.textContent), "First item", "the next Tab does not reach the content after the mark")
      await settle(page)
      assert.equal(await button(page).isVisible(), false, "the button stays shown at the top")
      assert.equal(await scrollOf(page, false), 0, "the window moved")
      await context.close()
    })
  }

  await check("the section before a wide space stays current in it, and none is current above the first", async () => {
    const { page, context } = await open({})
    await page.addStyleTag({ content: "section { margin-block: 100vh }" })
    await settle(page)
    assert.deepEqual(await currentSections(page), [], "a section is current above the first one")
    await placeSection(page, false, "summary")
    await settle(page)
    assert.deepEqual(await currentSections(page), ["summary"])
    await page.evaluate(() => window.scrollBy(0, document.getElementById("summary").getBoundingClientRect().bottom - 50))
    await settle(page)
    assert.deepEqual(await currentSections(page), ["summary"], "the space after a section has none current")
    await page.evaluate(() => window.scrollTo(0, 0))
    await settle(page)
    assert.deepEqual(await currentSections(page), [], "the first section stays current above it")
    await context.close()
  })

  await check("window: when the whole page fits, the last section is not current at the top", async () => {
    const { page, context } = await open({ path: "/?short=1" })
    await settle(page)
    assert.ok(!(await currentSections(page)).includes("notes"), "the last section is marked at the top of a page that fits")
    await context.close()
  })

  for (const pane of [false, true]) {
    const name = pane ? "pane" : "window"
    await check(`${name}: the section being read is current, and the last short section at the end`, async () => {
      const { page, context } = await open({ pane })
      await settle(page)
      assert.deepEqual(await currentSections(page), ["summary"], "the first section is not current at the top")
      await placeSection(page, pane, "background")
      await settle(page)
      assert.deepEqual(await currentSections(page), ["background"], "the section crossing the reading line is not current")
      await placeSection(page, pane, "findings")
      await settle(page)
      assert.deepEqual(await currentSections(page), ["findings"], "the third section is not current")
      await scrollToEnd(page, pane)
      await settle(page)
      assert.deepEqual(await currentSections(page), ["notes"], "the short last section is not current at the end")
      // Up a little, so the last section is partly out of view: the section on the reading
      // line is current again, not the last one.
      await page.evaluate(pane => {
        if (pane) document.getElementById("pane").scrollTop -= 60
        else window.scrollBy(0, -60)
      }, pane)
      await settle(page)
      assert.deepEqual(await currentSections(page), ["findings"], "the last section stays current once it is partly out of view")
      await context.close()
    })

    await check(`${name}: following a link scrolls to the section, focuses it and sets the fragment`, async () => {
      const { page, context } = await open({ pane })
      await settle(page)
      const before = await page.evaluate(() => history.length)
      await indexLink(page, "Findings").click()
      await page.waitForFunction(() => location.hash === "#findings")
      await settle(page)
      assert.ok(Math.abs(await sectionTopInScroller(page, pane, "findings")) < 2, "the section is not at the top of the scroller")
      assert.equal(await page.evaluate(() => document.activeElement.id), "findings", "focus did not move to the section")
      assert.equal(await page.evaluate(() => history.length), before + 1, "the fragment was not added as one history entry")
      assert.deepEqual(await currentSections(page), ["findings"], "the followed section is not current")
      if (pane) assert.equal(await scrollOf(page, false), 0, "the window moved")
      await context.close()
    })

    await check(`${name}: a modifier click leaves the link native and keeps this page`, async () => {
      const { page, context } = await open({ pane })
      await settle(page)
      const tab = context.waitForEvent("page")
      await indexLink(page, "Notes and sources").click({ modifiers: ["Control"] })
      const popup = await tab
      await popup.waitForLoadState("domcontentloaded")
      assert.match(popup.url(), /#notes$/, "the new tab does not open the section")
      await popup.close()
      assert.equal(await page.evaluate(() => location.hash), "", "this page moved")
      await context.close()
    })
  }

  // Before the client loads the page is the server's HTML. The fixture cannot render that
  // here, so this static page has the same markup: the index links are fragment links and
  // the sections carry their IDs. Only the browser's own fragment navigation runs.
  for (const pane of [false, true]) {
    await check(`${pane ? "pane" : "window"}: the links move to the section before the client loads`, async () => {
      const { page, context } = await open({ pane, js: false, path: "/static" })
      await indexLink(page, "Findings").click()
      // Without a script the page has no animation frames, so the hash is polled from Node.
      for (let i = 0; i < 100 && (await page.evaluate(() => location.hash)) !== "#findings"; i++) await new Promise(done => setTimeout(done, 20))
      assert.equal(await page.evaluate(() => location.hash), "#findings", "the fragment was not set")
      assert.ok(Math.abs(await sectionTopInScroller(page, pane, "findings")) < 2, "the browser did not scroll to the section, pane " + pane)
      await context.close()
    })
  }

  await check("on a phone the index is a row that keeps the current link in view without moving the page", async () => {
    const { page, context } = await open({ pane: true, width: 320 })
    await settle(page)
    const row = page.getByRole("navigation", { name: "On this page" })
    assert.equal(await row.evaluate(el => getComputedStyle(el.querySelector("ul")).flexDirection), "row", "the index is not a row")
    assert.ok(await row.evaluate(el => el.scrollWidth > el.clientWidth), "the links fit, so the row never scrolls and the check means nothing")
    await scrollToEnd(page, true)
    await settle(page)
    const last = await indexLink(page, "Notes and sources").evaluate(el => {
      const box = el.closest("nav").getBoundingClientRect(), link = el.getBoundingClientRect()
      return { inside: link.left >= box.left - 1 && link.right <= box.right + 1, moved: el.closest("nav").scrollLeft }
    })
    assert.ok(last.inside, "the current link is not in view in the row")
    assert.ok(last.moved > 0, "the row did not scroll")
    assert.equal(await scrollOf(page, false), 0, "the page moved")
    await context.close()
  })

  await check("reduced motion: the press scrolls at once, not smoothly", async () => {
    const { page, context } = await open({ reduced: true })
    await scrollTo(page, false, 600)
    await button(page).waitFor({ state: "visible" })
    await button(page).click()
    assert.equal(await scrollOf(page, false), 0, "the scroll was not instant under reduced motion")
    await context.close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Scroll widget checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}

async function check(name, run) {
  try {
    await run()
  } catch (e) {
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}
