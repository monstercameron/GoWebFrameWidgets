// Checks the BottomBar in Chromium: that it is fixed to the bottom edge and hidden from
// the medium width up, that the page keeps its last row and footer clear of it at the end
// of the scroll, that a toast sits above it, that it publishes its height and that the
// items run right to left. Then, with five destinations: that every label shows whole at
// 360 and 320, that the columns do not move with the current page, that long labels give way
// before the short ones, and that a command is a link but never the current page. Set SHOTS
// to a directory to keep pictures. Nothing leaves the machine: every other origin is refused.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-bottombar-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./bottombar"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Bottom bar</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(width, height = 800) {
    const context = await browser.newContext({ viewport: { width, height } })
    await context.route(/.*/, route => route.request().url().startsWith(origin) ? route.continue() : route.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/")
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#bottom").waitFor({ state: "attached" })
    return { context, page }
  }
  const box = locator => locator.boundingBox()
  const bar = page => page.locator("nav[data-bottom-bar]")
  const scrollToEnd = page => page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))

  // 390: the bar sits on the bottom edge, and the page keeps its end clear of it.
  const phone = await open(390)
  const p = phone.page
  await check("the bar is fixed to the bottom edge at 390", async () => {
    const rect = await box(bar(p))
    const viewport = await p.evaluate(() => innerHeight)
    assert.ok(Math.abs(rect.y + rect.height - viewport) < 1, `bar bottom ${rect.y + rect.height}, viewport ${viewport}`)
    assert.ok(Math.abs(rect.height - 56) < 1, `bar height ${rect.height}, want the 3.5rem token (56px)`)
    assert.equal(await p.evaluate(() => getComputedStyle(document.getElementById("bottom")).position), "fixed")
  })
  await check("the root publishes the bar height at 390", async () => {
    const space = await p.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--w-bottom-bar-space").trim())
    assert.notEqual(space, "", "--w-bottom-bar-space is not set on the root")
  })
  await check("the link for the current page is marked", async () => {
    assert.equal(await p.getByRole("link", { name: "Home", exact: true }).getAttribute("aria-current"), "page")
    assert.equal(await p.locator('#bottom a[href$="/other"]').getAttribute("aria-current"), null)
  })
  await check("a page below a section marks the section, and not Home", async () => {
    await p.evaluate(() => { location.hash = "#/other/deep" })
    await p.waitForFunction(() => document.querySelector('#bottom a[href$="/other"]').getAttribute("aria-current") === "page")
    assert.equal(await p.locator('#bottom a[aria-current="page"]').count(), 1)
    await p.evaluate(() => { location.hash = "#/" })
    await p.locator("#last-row").waitFor()
  })
  await check("the last row and the footer are not covered at the end of the scroll", async () => {
    await scrollToEnd(p)
    const bottom = await box(bar(p))
    for (const selector of ["#last-row", "#foot"]) {
      const rect = await box(p.locator(selector))
      assert.ok(rect.y + rect.height <= bottom.y + 0.5, `${selector} ends at ${rect.y + rect.height}, under the bar at ${bottom.y}`)
    }
    const covered = await p.evaluate(() => {
      const r = document.getElementById("last-row").getBoundingClientRect()
      return document.getElementById("bottom").contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2))
    })
    assert.equal(covered, false, "the bar paints over the last row")
  })
  await check("a toast sits above the bar", async () => {
    await p.locator("#show-toast").click()
    const text = await box(p.getByRole("region", { name: "Notifications" }).getByText("Saved", { exact: true }))
    const bottom = await box(bar(p))
    assert.ok(text.y + text.height <= bottom.y, `toast ends at ${text.y + text.height}, over the bar at ${bottom.y}`)
  })
  await check("the bar's labels stay visible and its items stay inside it", async () => {
    for (const item of await p.locator("#bottom li").all()) {
      const rect = await box(item)
      const barRect = await box(bar(p))
      assert.ok(rect.x >= barRect.x && rect.x + rect.width <= barRect.x + barRect.width + 0.5, "an item sticks out of the bar")
    }
    assert.ok(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
  })
  await check("the items run right to left in Arabic", async () => {
    await p.locator("#to-arabic").click()
    await p.waitForFunction(() => document.documentElement.dir === "rtl")
    const lefts = await p.evaluate(() => [...document.querySelectorAll("#bottom li")].map(li => li.getBoundingClientRect().left))
    assert.equal(lefts.length, 3)
    assert.ok(lefts[0] > lefts[1] && lefts[1] > lefts[2], `left edges ${lefts}, want the first item on the right`)
  })
  await phone.context.close()

  // 320: a long label does not widen the page or push the bar off the screen.
  const narrow = await open(320)
  await check("a long label does not break the bar at 320", async () => {
    const rect = await box(bar(narrow.page))
    assert.ok(rect.width <= 320 + 0.5 && rect.x >= 0, `bar ${rect.x}..${rect.x + rect.width} on a 320 screen`)
    assert.ok(await narrow.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways at 320")
  })
  await narrow.context.close()

  // 1280: the bar is hidden and adds no room.
  const wide = await open(1280)
  const w = wide.page
  await check("the bar is hidden and adds no space at 1280", async () => {
    assert.equal(await bar(w).isVisible(), false)
    assert.equal(await w.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--w-bottom-bar-space").trim()), "")
    assert.equal(await w.evaluate(() => getComputedStyle(document.getElementById("shell")).paddingBottom), "0px")
  })
  await wide.context.close()

  // Five destinations, with a finger.
  const settle = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 60)))))
  async function five(words, width, { height = 740, insets, rootSize } = {}) {
    const context = await browser.newContext({ viewport: { width, height }, hasTouch: true, isMobile: true, reducedMotion: "reduce" })
    await context.route(/.*/, route => route.request().url().startsWith(origin) ? route.continue() : route.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    if (insets) await (await context.newCDPSession(page)).send("Emulation.setSafeAreaInsetsOverride", { insets })
    await page.goto(origin + "/#/bar/" + words)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#five").waitFor()
    await page.evaluate(([rtl, size]) => {
      if (rtl) document.documentElement.dir = "rtl"
      if (size) document.documentElement.style.fontSize = size
    }, [words === "ar", rootSize])
    await settle(page)
    return { context, page }
  }
  const entries = page => page.evaluate(() => [...document.querySelectorAll("#five li")].map(li => {
    const target = li.firstElementChild, label = target.lastElementChild, badge = target.firstElementChild.children[1]
    const range = document.createRange()
    range.selectNodeContents(label)
    const box = r => ({ left: r.left, right: r.right, width: r.width, height: r.height })
    return { name: label.textContent, target: box(target.getBoundingClientRect()), label: box(label.getBoundingClientRect()), words: box(range.getBoundingClientRect()),
      icon: box(target.firstElementChild.firstElementChild.getBoundingClientRect()), badge: badge && box(badge.getBoundingClientRect()), cut: label.scrollWidth > label.clientWidth }
  }))
  const go = async (page, path) => { await page.evaluate(p => { location.hash = "#" + p }, path); await page.waitForFunction(p => document.getElementById("where").textContent.startsWith(p.split("?")[0]) && document.getElementById("where").textContent.endsWith("?" + (p.split("?")[1] || "")), path); await settle(page) }
  const current = page => page.locator('#five [aria-current="page"]').evaluateAll(all => all.map(el => el.lastElementChild.textContent))
  const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "bottombar-" + name + ".png") }) }
  const inside = (list, width) => {
    assert.ok(Math.min(...list.map(e => e.target.left)) >= -0.5 && Math.max(...list.map(e => e.target.right)) <= width + 0.5, "an entry is off the screen")
  }

  for (const width of [360, 320]) for (const words of ["en", "es", "ar"]) {
    await check(`every label is whole at ${width} in ${words}, on every page`, async () => {
      const { context, page } = await five(words, width)
      let first
      for (const path of ["", "/transactions", "/budgets"]) {
        await go(page, "/bar/" + words + path)
        const list = await entries(page)
        assert.deepEqual(list.filter(e => e.cut || e.words.width > e.label.width + 0.5).map(e => e.name), [], "labels cut on " + path)
        assert.deepEqual(list.filter(e => e.words.height > e.label.height).map(e => e.name), [], "letters cut below the line")
        for (const e of list) assert.ok(e.target.width >= 44 && e.target.height >= 44, `${e.name} is ${e.target.width} x ${e.target.height}`)
        inside(list, width)
        const lefts = list.map(e => e.target.left)
        first ||= lefts
        lefts.forEach((x, i) => assert.ok(Math.abs(x - first[i]) < 0.1, `${list[i].name} moved from ${first[i]} to ${x} on ${path}`))
        list.forEach((e, i) => {
          if (!e.badge) return
          for (const [j, other] of list.entries()) if (j !== i) for (const box of [other.icon, other.badge]) {
            assert.ok(!box || e.badge.right <= box.left + 0.5 || e.badge.left >= box.right - 0.5, `the badge of ${e.name} covers ${other.name}`)
          }
        })
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
      }
      await shot(page, words + "-" + width)
      await context.close()
    })
  }
  await check("a bar of short words has even columns", async () => {
    const { context, page } = await five("short", 360)
    const widths = (await entries(page)).map(e => e.target.width)
    assert.ok(Math.max(...widths) - Math.min(...widths) < 12, `columns ${widths}`)
    await shot(page, "short-360")
    await context.close()
  })
  await check("labels that cannot fit are cut, and the short ones stay whole", async () => {
    const { context, page } = await five("long", 320)
    const list = await entries(page)
    assert.deepEqual(list.filter(e => e.cut).map(e => e.name), ["Account transactions", "Budgets and spending plans"])
    assert.equal(await page.locator("#five li span").last().evaluate(el => getComputedStyle(el).textOverflow), "ellipsis")
    for (const e of list) assert.ok(e.target.width >= 44, `${e.name} is ${e.target.width} wide`)
    inside(list, 320)
    await shot(page, "long-320")
    await context.close()
  })
  await check("text at 200% keeps every entry on the screen and at least 44 pixels wide", async () => {
    const { context, page } = await five("en", 320, { rootSize: "32px" })
    const list = await entries(page)
    inside(list, 320)
    for (const e of list) assert.ok(e.target.width >= 44 && e.target.height >= 44, `${e.name} is ${e.target.width} x ${e.target.height}`)
    list.forEach((e, i) => assert.ok(!i || e.target.left >= list[i - 1].target.right - 0.5, `${e.name} covers its neighbour`))
    await shot(page, "zoom-320")
    await context.close()
  })
  await check("the entries keep clear of the safe areas at the sides and the bottom", async () => {
    const { context, page } = await five("en", 667, { height: 375, insets: { left: 47, right: 40, bottom: 21 } })
    const list = await entries(page)
    assert.ok(list[0].target.left >= 47 && list[4].target.right <= 627, `entries ${list[0].target.left}..${list[4].target.right}`)
    const bottom = await page.locator("#five ul").evaluate(el => el.getBoundingClientRect().bottom)
    assert.ok(Math.abs(bottom - 354) <= 1, `the list ends at ${bottom}`)
    await shot(page, "safe-667")
    await context.close()
  })
  await check("a command is a link that is never the current page", async () => {
    const { context, page } = await five("en", 360)
    assert.deepEqual(await current(page), ["Home"])
    await go(page, "/bar/en/transactions")
    assert.deepEqual(await current(page), ["Transactions"], "Home holds this page too, but further away")
    const add = page.getByRole("link", { name: /Add/ })
    assert.equal(await add.getAttribute("href"), "#/bar/en/transactions?open=new")
    await page.evaluate(() => { window.kept = [...document.querySelectorAll("#five a")] })
    await add.focus()
    await page.keyboard.press("Enter")
    await page.waitForFunction(() => location.hash === "#/bar/en/transactions?open=new")
    await settle(page)
    assert.deepEqual(await current(page), ["Transactions"])
    assert.equal(await page.evaluate(() => kept.every(a => a.isConnected) && document.activeElement === kept[2]), true, "the links were drawn again or lost the focus")
    await go(page, "/bar/en/transactions/42")
    assert.deepEqual(await current(page), ["Transactions"])
    await go(page, "/bar/en/budgets")
    assert.deepEqual(await current(page), ["Budgets"])
    await context.close()
  })
  await check("axe passes and the label is read once in light, dark and contrast", async () => {
    const { context, page } = await five("en", 360)
    assert.equal(await page.getByRole("link", { name: "Budgets", exact: true }).count(), 1)
    for (const mode of ["light", "dark", "contrast"]) {
      await page.evaluate(m => document.getElementById("root").setAttribute("data-theme", m), mode)
      await settle(page)
      await page.evaluate(axeSource + "; void 0")
      const found = await page.evaluate(() => axe.run("#five", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"] }).then(r => r.violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" "))))
      assert.deepEqual(found, [], mode)
      await shot(page, mode + "-360")
    }
    await context.close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Bottom bar checks passed")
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
    throw new Error(name + "\n" + [...errors].join("\n"), { cause: e })
  }
}
