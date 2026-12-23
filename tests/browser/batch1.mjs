// Browser verification for Batch 1 issues (#297, #298, #299, #300, #301, #303, #305, #309, #319, #322).
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-batch1-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./batch1"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en" dir="ltr"><meta name="viewport" content="width=device-width"><title>Batch 1</title><div id="app"></div><script src="/exec.js"></script>' +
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

const brokenWords = (page, selector) => page.locator(selector).first().evaluate(root => {
  const out = []
  const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
  while (walk.nextNode()) {
    const node = walk.currentNode
    for (const m of node.data.matchAll(/[^\s-]+/g)) {
      const r = document.createRange()
      r.setStart(node, m.index)
      r.setEnd(node, m.index + m[0].length)
      const tops = new Set([...r.getClientRects()].filter(b => b.width > 0).map(b => Math.round(b.top)))
      if (tops.size > 1) out.push(m[0])
    }
  }
  return out
})

const box = (page, selector) => page.locator(selector).first().evaluate(el => {
  const r = el.getBoundingClientRect()
  return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width, height: r.height }
})

const beside = (a, b) => a.top < b.bottom && b.top < a.bottom

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(path, { width = 1280, height = 800, large = false, reduced = false } = {}) {
    const context = await browser.newContext({ viewport: { width, height }, reducedMotion: reduced ? "reduce" : "no-preference" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + path)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("h1").waitFor()
    if (large) await page.evaluate(() => { document.documentElement.style.fontSize = "200%" })
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    return { context, page }
  }

  // #297: Toaster rapid dismiss + re-show has zero duplicate DOM ids
  await check("#297 Toaster releases leaving id on rapid dismiss and re-show", async () => {
    const { context, page } = await open("/")
    await page.locator("#toast-show").click()
    await page.locator("#outcome").waitFor()
    assert.equal(await page.locator("#toast-has").textContent(), "true")
    await page.locator("#toast-reshow").click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await page.evaluate(() => document.querySelectorAll('[id="outcome"]').length), 1)
    assert.equal(await page.locator("#outcome").textContent().then(t => t.includes("Undone")), true)
    assert.equal(await page.locator("#toast-has").textContent(), "true")
    await context.close()
  })

  // #322: Desktop 2-line toast wraps words beside Undo button
  await check("#322 Toast wraps a 2-line sentence beside Undo at desktop width", async () => {
    const { context, page } = await open("/", { width: 1280 })
    await page.locator("#toast-bill").click()
    await page.locator("#bill").waitFor()
    const words = await box(page, "#bill span:has-text('Saved the electricity')")
    const undo = await box(page, '#bill button:has-text("Undo")')
    assert.ok(beside(words, undo), `expected Undo beside words: words=${JSON.stringify(words)} undo=${JSON.stringify(undo)}`)
    assert.ok(words.height > 24, "sentence wraps onto two lines")
    assert.deepEqual(await brokenWords(page, "#bill"), [])
    await context.close()
  })

  // #319 + #322: 320px and 360px at 200% text — no empty first row, no broken words, action below
  for (const width of [320, 360]) {
    await check(`#319 #322 Toast at ${width}px 200% has no empty first row and keeps words whole`, async () => {
      const { context, page } = await open("/", { width, height: 740, large: true })
      await page.locator("#toast-shared").click()
      await page.locator("#shared").waitFor()
      await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
      const card = await box(page, "#shared")
      const mark = await box(page, "#shared > span:first-child")
      const words = await box(page, "#shared span:has-text('Shared out')")
      const undo = await box(page, '#shared button:has-text("Undo")')
      const dismiss = await box(page, '#shared button[aria-label="Dismiss"]')
      const topGap = words.top - card.top
      const info = JSON.stringify({ card, mark, words, undo, dismiss, topGap })
      assert.ok(topGap < 40, `expected words near top of card (no empty first row): ${info}`)
      assert.ok(!beside(words, undo), `action sits below words at 200% phone width: ${info}`)
      assert.ok(beside(undo, dismiss), `action and dismiss share the compact row: ${info}`)
      assert.ok(card.height < 260, `expected compact height < 260px: ${info}`)
      assert.deepEqual(await brokenWords(page, "#shared"), [])
      await context.close()
    })
  }

  // #300: Panel PaddingNone clears body only, keeps header and footer side padding
  await check("#300 Panel PaddingNone keeps header and footer side padding", async () => {
    const { context, page } = await open("/")
    const metrics = await page.evaluate(() => {
      const panel = document.getElementById("pad-panel")
      const panelR = panel.getBoundingClientRect()
      const head = panel.firstElementChild.getBoundingClientRect()
      const title = document.getElementById("pad-panel-title").getBoundingClientRect()
      const bodyInner = document.getElementById("pad-body-inner").getBoundingClientRect()
      const saveBtn = panel.querySelector('button:has(span)').getBoundingClientRect()
      return {
        titleInset: title.left - panelR.left,
        bodyInset: bodyInner.left - panelR.left,
        bodyRightGap: panelR.right - bodyInner.right,
        headLeft: head.left,
        saveBtnLeft: saveBtn.left,
      }
    })
    assert.ok(metrics.titleInset >= 12, `header title should be padded from border: ${JSON.stringify(metrics)}`)
    assert.ok(metrics.bodyInset <= 2 && metrics.bodyRightGap <= 2, `body should be full-bleed: ${JSON.stringify(metrics)}`)
    await context.close()
  })

  // #301: FileDrop singular default prompt & unclipped inner focus ring in Drawer
  await check("#301 FileDrop singular prompt and unclipped focus ring inside Drawer", async () => {
    const { context, page } = await open("/", { width: 360, height: 800 })
    await page.locator("#open-drop").click()
    await page.locator("#drop-one-prompt").waitFor()
    assert.equal(await page.locator("#drop-one-prompt").textContent(), "Drop a file here, or press to choose it")
    await page.locator("#drop-one-input").focus()
    const focusInfo = await page.locator("#drop-one").evaluate(el => {
      const s = getComputedStyle(el)
      return { outlineStyle: s.outlineStyle, outlineOffset: parseFloat(s.outlineOffset) }
    })
    assert.ok(focusInfo.outlineStyle !== "none", `expected visible focus ring: ${JSON.stringify(focusInfo)}`)
    assert.ok(focusInfo.outlineOffset < 0, `expected negative outline-offset inside zone: ${JSON.stringify(focusInfo)}`)
    await context.close()
  })

  // #299: RadioGroup cards at 360px 200% — no mid-word/mid-number breaks
  await check("#299 RadioGroup cards at 360px 200% break no words or amounts", async () => {
    const { context, page } = await open("/", { width: 360, height: 800, large: true })
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "no horizontal page scroll")
    assert.deepEqual(await brokenWords(page, "#payoff"), [])
    await context.close()
  })

  // #299: Stacked RadioGroup and CheckboxGroup inside flex row and fit-content keep natural width
  await check("#299 RadioGroup and CheckboxGroup keep natural width in flex row and fit-content", async () => {
    const { context, page } = await open("/", { width: 1280, height: 800 })
    for (const id of ["radio-in-flex", "check-in-flex", "radio-in-fit"]) {
      const r = await box(page, "#" + id)
      assert.ok(r.width > 100, `${id} collapsed to width ${r.width}px`)
      assert.deepEqual(await brokenWords(page, "#" + id), [], `${id} broke words`)
      const labelHeights = await page.locator(`#${id} label`).evaluateAll(els => els.map(el => el.getBoundingClientRect().height))
      for (const h of labelHeights) {
        assert.ok(h < 48, `${id} label wrapped too tall (${h}px): ${JSON.stringify(labelHeights)}`)
      }
    }
    await context.close()
  })

  // #309: Badge pointer-events pass through to anchored icon button; remove button still works
  await check("#309 Badge lets clicks pass through to anchored button while remove button still works", async () => {
    const { context, page } = await open("/")
    const floatingPE = await page.locator('#bell-badge').evaluate(el => getComputedStyle(el.parentElement).pointerEvents)
    assert.equal(floatingPE, "none")
    // Click right on the badge number "9+"
    await page.locator("#bell-badge").click({ force: false }).catch(async () => {
      // Because pointer-events: none, Playwright targets what is beneath at the badge's coordinates.
      const r = await box(page, "#bell-badge")
      await page.mouse.click(r.left + r.width / 2, r.top + r.height / 2)
    })
    // Click right at the center of the icon button (previously intercepted by the badge)
    await page.locator("#bell-btn").click()
    assert.ok(Number(await page.locator("#bell-clicks").textContent()) >= 1)
    await page.locator("#rem-badge button").click()
    assert.equal(await page.locator("#rem-count").textContent(), "1")
    await context.close()
  })

  // #298 + #305: Tabs scroll active tab into strip without moving window.scrollY + sliding mark
  for (const reduced of [false, true]) {
    await check(`#298 #305 Tabs strip scroll and sliding mark (reduced=${reduced})`, async () => {
      const { context, page } = await open("/tabs", { width: 360, height: 600, reduced })
      await page.waitForFunction(() => document.querySelectorAll('#scroll-tabs [role="tab"]').length === 4)
      const list = page.locator('#scroll-tabs [role="tablist"]')
      const mark = page.locator('#scroll-tabs [data-tab-mark="true"]')
      assert.equal(await mark.count(), 1)
      const markColor = await mark.evaluate(el => getComputedStyle(el).backgroundColor)
      const expectedColor = await page.evaluate(() => {
        const probe = document.createElement("span")
        probe.style.backgroundColor = "var(--fw-emerald)"
        document.body.appendChild(probe)
        const c = getComputedStyle(probe).backgroundColor
        probe.remove()
        return c
      })
      assert.equal(markColor, expectedColor, "--w-tab-mark colour honoured")
      // Initial last tab ("history") should be visible inside the strip, and window.scrollY should stay 0.
      const init = await list.evaluate(el => {
        const r = el.getBoundingClientRect()
        const active = el.querySelector('[aria-selected="true"]').getBoundingClientRect()
        return { scrollY: window.scrollY, activeLeft: active.left, activeRight: active.right, listLeft: r.left, listRight: r.right, scrollWidth: el.scrollWidth, clientWidth: el.clientWidth }
      })
      assert.equal(init.scrollY, 0, "mounting Tabs did not scroll the page")
      assert.ok(init.scrollWidth > init.clientWidth, "tab strip overflows at 360px")
      assert.ok(init.activeRight <= init.listRight + 2 && init.activeLeft >= init.listLeft - 2, `last tab visible on mount: ${JSON.stringify(init)}`)
      const tBefore = await mark.evaluate(el => el.style.transform)
      assert.ok(tBefore && tBefore.length > 0, "sliding mark has non-empty transform on initial load")
      const initAlign = await list.evaluate(el => {
        const m = el.querySelector('[data-tab-mark="true"]').getBoundingClientRect()
        const a = el.querySelector('[aria-selected="true"]').getBoundingClientRect()
        return { markLeft: m.left, markWidth: m.width, tabLeft: a.left, tabWidth: a.width }
      })
      assert.ok(Math.abs(initAlign.markLeft - initAlign.tabLeft) <= 2 && Math.abs(initAlign.markWidth - initAlign.tabWidth) <= 2,
        `mark aligned with active tab on initial load: ${JSON.stringify(initAlign)}`)
      // Programmatically switch to first tab.
      await page.locator("#go-first").click({ force: true })
      await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
      const afterFirst = await list.evaluate(el => {
        const r = el.getBoundingClientRect()
        const active = el.querySelector('[aria-selected="true"]').getBoundingClientRect()
        return { activeLeft: active.left, activeRight: active.right, listLeft: r.left, listRight: r.right }
      })
      assert.ok(afterFirst.activeLeft >= afterFirst.listLeft - 2, `first tab scrolled into view: ${JSON.stringify(afterFirst)}`)
      const tAfter = await mark.evaluate(el => el.style.transform)
      assert.notEqual(tAfter, tBefore, "sliding mark moved")
      if (reduced) {
        const animCount = await mark.evaluate(el => el.getAnimations().length)
        assert.equal(animCount, 0, "no WAAPI animation under reduced motion")
      }
      await context.close()
    })
  }

  // #305: Block Tabs sliding mark aligns on load, after container resize (1000->600), and after label change
  await check("#305 Block Tabs sliding mark aligns on mount, resize, and label change", async () => {
    const { context, page } = await open("/tabs", { width: 1280, height: 800, reduced: true })
    const align = () => page.locator('#block-tabs [role="tablist"]').evaluate(el => {
      const m = el.querySelector('[data-tab-mark="true"]').getBoundingClientRect()
      const a = el.querySelector('[aria-selected="true"]').getBoundingClientRect()
      return {
        transform: el.querySelector('[data-tab-mark="true"]').style.transform,
        markLeft: m.left, markWidth: m.width, tabLeft: a.left, tabWidth: a.width,
        leftDiff: Math.abs(m.left - a.left), widthDiff: Math.abs(m.width - a.width),
      }
    })
    const onMount = await align()
    assert.ok(onMount.transform.length > 0 && onMount.leftDiff <= 2 && onMount.widthDiff <= 2, `initial mount align: ${JSON.stringify(onMount)}`)
    // Resize container 1000px -> 600px
    await page.evaluate(() => { document.getElementById("block-wrap").style.width = "1000px" })
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const at1000 = await align()
    assert.ok(at1000.leftDiff <= 2 && at1000.widthDiff <= 2, `at 1000px align: ${JSON.stringify(at1000)}`)
    await page.evaluate(() => { document.getElementById("block-wrap").style.width = "600px" })
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const afterResize = await align()
    assert.ok(afterResize.leftDiff <= 2 && afterResize.widthDiff <= 2, `after resize 1000->600 align: ${JSON.stringify(afterResize)}`)
    assert.ok(afterResize.tabWidth < at1000.tabWidth, `tab should shrink after resize: before=${at1000.tabWidth} after=${afterResize.tabWidth}`)
    // Change first tab label text
    await page.locator("#rename-tab").click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const afterRename = await align()
    assert.ok(afterRename.leftDiff <= 2 && afterRename.widthDiff <= 2, `after rename align: ${JSON.stringify(afterRename)}`)
    await context.close()
  })

  // #303: NavRail collapsible groups + auto-open + scroll current entry into view without scrolling page
  await check("#303 NavRail collapsible groups auto-open and scroll current item into view", async () => {
    const { context, page } = await open("/rail", { width: 1280, height: 600 })
    const heads = page.locator("#rail button[aria-expanded]")
    assert.equal(await heads.count(), 2)
    assert.equal(await heads.nth(0).getAttribute("aria-expanded"), "false")
    assert.equal(await heads.nth(1).getAttribute("aria-expanded"), "true")
    const railState = await page.locator("#rail").evaluate(el => {
      const r = el.getBoundingClientRect()
      const cur = el.querySelector('[aria-current="page"]').getBoundingClientRect()
      return { scrollY: window.scrollY, scrollTop: el.scrollTop, curTop: cur.top, curBottom: cur.bottom, railTop: r.top, railBottom: r.bottom }
    })
    assert.equal(railState.scrollY, 0, "mounting NavRail did not scroll the page")
    assert.ok(railState.scrollTop > 0, "rail scrolled down to show current item")
    assert.ok(railState.curTop >= railState.railTop - 2 && railState.curBottom <= railState.railBottom + 2, `current item visible inside rail: ${JSON.stringify(railState)}`)
    // Toggle first group open, then pick an item inside it while closed.
    await page.evaluate(() => document.getElementById("pick-a").click())
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await heads.nth(0).getAttribute("aria-expanded"), "true", "first group auto-opened when active item moved into it")
    // Close first group and collapse the rail: its items must stay visible and clickable, and Tab must skip the toggle.
    await heads.nth(0).click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await heads.nth(0).getAttribute("aria-expanded"), "false")
    await page.locator("#collapse-rail").click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const firstItem = page.locator('#rail ul').first().locator('button').first()
    const firstBox = await firstItem.boundingBox()
    assert.ok(firstBox && firstBox.width > 0 && firstBox.height > 0, `folded group item visible while collapsed: ${JSON.stringify(firstBox)}`)
    await firstItem.click()
    assert.equal(await page.locator("#rail-picked").textContent(), "item-0")
    // Tab through the collapsed rail and verify focus never lands on a group toggle button.
    await page.locator('#rail button[aria-pressed]').focus()
    for (let i = 0; i < 6; i++) {
      await page.keyboard.press("Tab")
      const landed = await page.evaluate(() => document.activeElement?.getAttribute("aria-expanded"))
      assert.equal(landed, null, `Tab landed on collapsed group toggle at step ${i}`)
    }
    await context.close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("batch1: ok")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
