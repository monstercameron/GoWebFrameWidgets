// Checks a NavRail with GroupsFn in Chromium: that the focus and the scroll position of the
// rail survive adding, renaming, reordering and removing other items, that the focused item
// keeps the focus when it moves, goes to another group, or gets a new label, badge, icon or
// address, that the focus goes to a neighbour when the item goes away, that the rail never
// takes a focus that is elsewhere, that a command is never the current entry, and that a group without items is not drawn. Set
// SHOTS to a directory to save screenshots.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-navrail-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./navrail"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Navigation rail</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(width) {
    const context = await browser.newContext({ viewport: { width, height: 600 }, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#rail li").first().waitFor()
    return { context, page }
  }
  // edit changes the data and lets the browser draw, so scroll anchoring has run.
  const edit = (page, ...edits) => page.evaluate(async list => {
    const field = document.getElementById("edit")
    for (const e of list) {
      field.value = e
      field.dispatchEvent(new Event("input", { bubbles: true }))
    }
    await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
  }, edits)
  const item = (page, id) => page.locator(`#rail [data-nav-item="${id}"]`)
  const focused = page => page.evaluate(() => document.activeElement.dataset.navItem || document.activeElement.id || document.activeElement.tagName)
  const top = (page, id) => item(page, id).evaluate(el => el.getBoundingClientRect().top)
  const scrolled = page => page.locator("#rail").evaluate(el => el.scrollTop)
  const headings = page => page.locator("#rail p").allTextContents()

  // Each edit leaves the focus on the item, the item's element in place when it can stay,
  // and what the reader was looking at where it was.
  for (const [name, edits, same] of [
    ["an item added above", ["add:main:0:x"], true],
    ["an item added below", ["add:own:9:x"], true],
    ["an item removed above", ["remove:m3"], true],
    ["another item renamed", ["set:m29:name:Renamed", "set:p1:name:Renamed"], true],
    ["another item's address, badge and icon", ["set:m29:href:/other", "set:p1:badge:4", "set:p1:icon:+"], true],
    ["a new badge, label and icon on the item itself", ["set:p2:badge:7", "set:p2:name:Mine", "set:p2:drawn"], true],
    ["a new address on the item itself", ["set:p2:href:/mine"], false],
  ]) await check(name, async () => {
    const { context, page } = await open(1280)
    await item(page, "p2").focus()
    const [y, scroll] = [await top(page, "p2"), await scrolled(page)]
    assert.ok(scroll > 100, `the rail scrolled by ${scroll} to show the item`)
    await item(page, "p2").evaluate(el => { window.held = el })
    await edit(page, ...edits)
    assert.equal(await focused(page), "p2")
    assert.ok(Math.abs(await top(page, "p2") - y) <= 1, `the item went from ${y} to ${await top(page, "p2")}`)
    assert.ok(await scrolled(page) > 100, "the rail went back to its start")
    assert.equal(await item(page, "p2").evaluate(el => el === window.held), same)
    await context.close()
  })

  // A move takes the element itself somewhere else. Focus stays on the item, and
  // either the rail keeps its scroll offset or (with moveBefore in Werks v1.24+)
  // scroll anchoring follows the focused group to keep it visible.
  for (const [name, edits, allowFollow] of [
    ["its group reversed", ["reverse:own"], false],
    ["the item moved to the first place", ["move:p2:own:0"], false],
    ["the item moved to another group", ["move:p2:main:29"], false],
    ["the item moved out of sight", ["move:p2:main:0"], false],
    ["the groups reversed", ["groups"], true],
  ]) await check(name, async () => {
    const { context, page } = await open(1280)
    await item(page, "p2").focus()
    assert.ok(await scrolled(page) > 100)
    await edit(page, ...edits)
    assert.equal(await focused(page), "p2")
    const sc = await scrolled(page)
    if (allowFollow) {
      const y = await top(page, "p2")
      const box = await page.locator("#rail").evaluate(el => el.getBoundingClientRect().height)
      assert.ok(sc > 100 || (y >= 0 && y < box), `focused item left view: scroll=${sc}, top=${y}, railH=${box}`)
    } else {
      assert.ok(sc > 100, "the rail went back to its start")
    }
    await context.close()
  })

  const wide = await open(1280)
  const w = wide.page
  await check("an empty group is not drawn, and one that gets its first item is", async () => {
    assert.deepEqual(await headings(w), ["Main", "Your pages"])
    await edit(w, "add:none:0:first")
    assert.deepEqual(await headings(w), ["Main", "Nothing here", "Your pages"])
    await edit(w, "remove:first")
    assert.deepEqual(await headings(w), ["Main", "Your pages"])
  })
  await check("a changed item shows its new content and runs its new handler", async () => {
    await edit(w, "set:p4:name:Budget", "set:p4:badge:9", "set:p4:icon:+")
    assert.equal(await item(w, "p4").textContent(), "+Budget9")
    await item(w, "p4").click()
    assert.equal(await w.locator("#done").textContent(), "p4 Budget")
    assert.equal(await item(w, "p4").getAttribute("aria-current"), "page")
    await edit(w, "set:p4:href:/budget")
    assert.equal(await item(w, "p4").evaluate(el => el.tagName + " " + el.getAttribute("href")), "A #/budget")
  })
  await check("a command is never the current entry", async () => {
    const marked = () => w.locator('#rail [aria-current="page"]').evaluateAll(all => all.map(el => el.getAttribute("data-nav-item")))
    await edit(w, "set:p5:command:true")
    await item(w, "p5").click()
    assert.equal(await w.locator("#done").textContent(), "p5 Page 5")
    assert.deepEqual(await marked(), [], "p4, pressed last, is a link to another page by now")
    await item(w, "p3").click()
    await item(w, "p5").click()
    assert.deepEqual(await marked(), ["p3"], "a command took the mark")
    await w.evaluate(() => { location.hash = "#/m1" })
    await w.waitForFunction(() => document.querySelector('[data-nav-item="m1"]').getAttribute("aria-current") === "page")
    await edit(w, "set:m2:href:/m1?open=new")
    assert.ok((await marked()).includes("m2"), "without Command the router marks both")
    await edit(w, "set:m2:command:true")
    assert.ok((await marked()).includes("m1") && !(await marked()).includes("m2"), "the command is still marked")
    await item(w, "m2").click()
    await w.waitForFunction(() => location.hash === "#/m1?open=new")
    assert.ok((await marked()).includes("m1") && !(await marked()).includes("m2"), "the command is marked after a press")
    await w.evaluate(() => { location.hash = "#/" })
    await w.waitForFunction(() => !document.querySelector('[data-nav-item="m1"]').getAttribute("aria-current"))
  })
  await check("the focus goes to the next item when its item goes away, and to the last one at the end", async () => {
    await item(w, "p7").focus()
    await edit(w, "remove:p7")
    assert.equal(await focused(w), "p8")
    await edit(w, "set:p8:disabled")
    assert.equal(await focused(w), "p9")
    await edit(w, "remove:p9")
    assert.equal(await focused(w), "p6")
    await edit(w, "clear:own")
    assert.equal(await focused(w), "m29")
  })
  await check("an item goes back with the keyboard in the order that is shown", async () => {
    await edit(w, "reverse:main")
    await item(w, "m10").focus()
    await w.keyboard.press("Tab")
    assert.equal(await focused(w), "m9")
  })
  await check("a focus outside the rail stays there", async () => {
    await w.locator("#outside").focus()
    await edit(w, "remove:m9", "reverse:main", "groups")
    assert.equal(await focused(w), "outside")
    await item(w, "m10").focus()
    await w.evaluate(() => document.activeElement.blur())
    await edit(w, "remove:m10", "reverse:main")
    assert.equal(await focused(w), "BODY")
  })
  await wide.context.close()

  // The lists keep their names and the page its shape, in each mode, width and direction.
  for (const [width, mode, lang] of [[375, "light", "en"], [375, "dark", "en"], [375, "contrast", "en"], [375, "light", "ar"], [1280, "light", "en"], [1280, "dark", "en"], [1280, "contrast", "en"], [1280, "dark", "ar"]]) {
    const name = `${width}-${mode}-${lang}`
    await check("axe and layout " + name, async () => {
      const { context, page } = await open(width)
      await edit(page, "mode:" + mode, "lang:" + lang, "clear:main", "add:main:0:x", "add:main:1:y", "set:x:badge:12", "set:y:drawn", "set:p3:disabled", "set:p5:icon:", "groups")
      await item(page, "p2").focus()
      await page.keyboard.press("Tab")
      await page.keyboard.press("Shift+Tab")
      assert.deepEqual(await headings(page), ["Your pages", "Main"])
      const lists = await page.locator("#rail ul").evaluateAll(all => all.map(ul => document.getElementById(ul.getAttribute("aria-labelledby")).textContent))
      assert.deepEqual(lists, ["Your pages", "Main"])
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
      if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, name + ".png") })
      await page.addScriptTag({ content: axeSource })
      const found = await page.evaluate(async () => (await axe.run("#rail", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
      assert.deepEqual(found, [], "axe violations")
      await context.close()
    })
  }

  await check("GroupsFn folded group stays reachable when rail is collapsed", async () => {
    const context = await browser.newContext({ viewport: { width: 1280, height: 600 }, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    await page.goto(origin + "/#/folded")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    const rail = page.locator("#folded-rail")
    await rail.waitFor()
    const head = rail.locator("button[aria-expanded]")
    assert.equal(await head.getAttribute("aria-expanded"), "false")
    await rail.locator("button[aria-pressed]").click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const first = rail.locator('[data-nav-item="f1"]')
    const box = await first.boundingBox()
    assert.ok(box && box.width > 0 && box.height > 0, `item hidden when collapsed: ${JSON.stringify(box)}`)
    await first.click()
    assert.equal(await page.locator("#folded-picked").textContent(), "f1")
    await rail.locator("button[aria-pressed]").focus()
    for (let i = 0; i < 4; i++) {
      await page.keyboard.press("Tab")
      assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("aria-expanded")), null, "Tab landed on collapsed group toggle")
    }
    await context.close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Navigation rail checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
