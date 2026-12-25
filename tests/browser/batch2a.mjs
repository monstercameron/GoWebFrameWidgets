// Browser verification for Batch 2A issues (#306, #307, #308, #314, #315, #317, #318, #320).
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-batch2a-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./batch2a"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en" dir="ltr"><meta name="viewport" content="width=device-width"><title>Batch 2A</title><div id="app"></div><script src="/exec.js"></script>' +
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
    console.log("  ok:", name)
  } catch (e) {
    throw new Error([name, ...errors].join("\n"), { cause: e })
  }
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(path, { width = 1280, height = 800, large = false, forcedColors = "none" } = {}) {
    const context = await browser.newContext({ viewport: { width, height }, reducedMotion: "reduce", forcedColors })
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

  // #320: Dialog text-only scrolling body is focusable and scrollable via keyboard; non-overflowing body is not a tab stop.
  await check("#320 Dialog scrollable text-only body reachable by Tab and ArrowDown", async () => {
    const { context, page } = await open("/", { width: 360, height: 780, large: true })
    await page.locator("#open-long").click()
    await page.locator('[role="dialog"]').waitFor()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const region = page.locator('[role="dialog"] [role="region"][tabindex="0"]')
    assert.equal(await region.count(), 1, "overflowing text-only dialog body should have role=region tabindex=0")
    await region.focus()
    assert.equal(await region.evaluate(el => document.activeElement === el), true, "region must be focusable")
    const before = await region.evaluate(el => el.scrollTop)
    await page.keyboard.press("ArrowDown")
    await page.keyboard.press("ArrowDown")
    await page.keyboard.press("ArrowDown")
    await page.waitForFunction(b => {
      const el = document.querySelector('[role="dialog"] [role="region"][tabindex="0"]')
      return el && el.scrollTop > b
    }, before)
    const after = await region.evaluate(el => el.scrollTop)
    assert.ok(after > before, `expected scrollTop to increase: before=${before} after=${after}`)
    await page.keyboard.press("Escape")
    await page.locator('[role="dialog"]').waitFor({ state: "hidden" })

    await page.locator("#open-short").click()
    await page.locator('[role="dialog"]').waitFor()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await page.locator('[role="dialog"] [tabindex="0"]').count(), 0, "short dialog body must not be a tab stop")
    await context.close()
  })

  // #314: CommandPalette GroupHeadings, Rank, CommandsFn
  await check("#314 CommandPalette ranks prefix matches first, renders headings, updates CommandsFn", async () => {
    const { context, page } = await open("/")
    await page.locator("#add-cmd").click()
    await page.getByRole("button", { name: "Commands", exact: true }).click()
    await page.getByRole("combobox").waitFor()
    assert.equal(await page.locator('li[role="presentation"]').count(), 2, "expected 2 group headings")
    assert.equal(await page.locator('li[role="option"]').count(), 4, "expected dynamic command added via CommandsFn")
    const input = page.getByRole("combobox")
    await page.mouse.move(0, 0)
    await input.fill("open")
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const first = await page.locator('li[role="option"]').first().textContent()
    assert.ok(first.includes("Open document"), `expected ranked prefix match first, got ${first}`)
    await input.press("Enter")
    try {
      await page.waitForFunction(() => document.getElementById("cmd-result")?.textContent === "open-doc-v1")
    } catch (e) {
      const state = await page.evaluate(() => ({
        active: document.activeElement?.outerHTML?.slice(0, 160),
        result: document.getElementById("cmd-result")?.textContent,
        dialogOpen: !!document.querySelector('[role="dialog"]'),
        firstOpt: document.querySelector('li[role="option"]')?.outerHTML?.slice(0, 200),
      }))
      throw new Error(`#cmd-result stayed empty after Enter: ${JSON.stringify(state)}`, { cause: e })
    }
    assert.equal(await page.locator("#cmd-result").textContent(), "open-doc-v1")

    // Reopen, update CommandsFn while open (same ID, new OnRun + Shortcut + Leading), and click row.
    await page.getByRole("button", { name: "Commands", exact: true }).click()
    await page.getByRole("combobox").waitFor()
    assert.equal(await page.locator('[data-lead="v1"]').count(), 1, "initial v1 leading icon")
    assert.ok((await page.locator('li[role="option"]').filter({ hasText: "Open document" }).textContent()).includes("Ctrl+O"))
    await page.evaluate(() => document.getElementById("update-cmd").click())
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await page.locator('[data-lead="v2"]').count(), 1, "updated v2 leading icon")
    const opt = page.locator('li[role="option"]').filter({ hasText: "Open document" })
    assert.ok((await opt.textContent()).includes("Ctrl+Shift+O"), "updated shortcut rendered")
    await opt.click()
    await page.waitForFunction(() => document.getElementById("cmd-result")?.textContent === "open-doc-v2")
    assert.equal(await page.locator("#cmd-result").textContent(), "open-doc-v2", "click ran updated OnRun")

    // With 80 commands, filter and press ArrowDown 20 times: active row must be scrolled into view.
    await page.getByRole("button", { name: "Many commands" }).click()
    await page.getByRole("combobox").waitFor()
    await page.getByRole("combobox").fill("Match")
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    for (let i = 0; i < 20; i++) {
      await page.keyboard.press("ArrowDown")
    }
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const scrollInfo = await page.locator('[role="listbox"]').evaluate(list => {
      const lr = list.getBoundingClientRect()
      const act = list.querySelector('[aria-selected="true"]')
      const ar = act.getBoundingClientRect()
      return { text: act.textContent, scrollTop: list.scrollTop, actTop: ar.top, actBottom: ar.bottom, listTop: lr.top, listBottom: lr.bottom }
    })
    assert.ok(scrollInfo.scrollTop > 0, `expected listbox scrolled: ${JSON.stringify(scrollInfo)}`)
    assert.ok(scrollInfo.actTop >= scrollInfo.listTop - 2 && scrollInfo.actBottom <= scrollInfo.listBottom + 2,
      `active option scrolled into view: ${JSON.stringify(scrollInfo)}`)
    await page.keyboard.press("Escape")
    await context.close()
  })

  // #308: Menu nested submenu stays inside 360x740 viewport
  await check("#308 Menu nested submenu fits inside 360x740 phone viewport", async () => {
    const { context, page } = await open("/menu", { width: 360, height: 740 })
    await page.getByRole("button", { name: "More" }).click()
    await page.locator('[data-menu-parent="account"]').waitFor()
    await page.locator('[data-menu-parent="account"]').click()
    const sub = page.locator('[role="menu"]').nth(1)
    await sub.waitFor()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const rect = await sub.evaluate(el => {
      const r = el.getBoundingClientRect()
      return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }
    })
    assert.ok(rect.left >= 0 && rect.right <= 360, `submenu escaped [0, 360]: ${JSON.stringify(rect)}`)
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no horizontal overflow")
    await page.getByRole("menuitem", { name: "Primary Checking" }).click()
    assert.equal(await page.locator("#menu-picked").textContent(), "checking")
    await context.close()
  })

  // #306: Menu opened from mid-page on 360x800 phone stays clear of BottomBar, flips above trigger, and "Delete" is clickable.
  await check("#306 Menu and nested submenu stay clear of BottomBar on 360x800 phone", async () => {
    const { context, page } = await open("/menu-bar", { width: 360, height: 800 })
    const bar = page.locator("nav[data-bottom-bar]")
    await bar.waitFor()
    const trigger = page.getByRole("button", { name: "Row actions" })
    await trigger.click()
    const menu = page.locator('[role="menu"]').first()
    await menu.waitFor()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const rects = await page.evaluate(() => {
      const m = document.querySelector('[role="menu"]').getBoundingClientRect()
      const b = document.querySelector('nav[data-bottom-bar]').getBoundingClientRect()
      const t = document.querySelector('#bar-menu button').getBoundingClientRect()
      return {
        menu: { top: m.top, bottom: m.bottom },
        bar: { top: b.top, bottom: b.bottom },
        trigger: { top: t.top, bottom: t.bottom },
      }
    })
    assert.ok(rects.menu.bottom <= rects.bar.top + 0.5, `menu overlaps BottomBar: ${JSON.stringify(rects)}`)
    assert.ok(rects.menu.bottom <= rects.trigger.top + 0.5, `menu should flip above trigger when BottomBar leaves too little space: ${JSON.stringify(rects)}`)
    const del = page.getByRole("menuitem", { name: "Delete" })
    const delRect = await del.boundingBox()
    assert.ok(delRect && delRect.y + delRect.height <= rects.bar.top + 0.5, `Delete entry overlaps BottomBar: ${JSON.stringify(delRect)} bar=${rects.bar.top}`)
    await del.click()
    assert.equal(await page.locator("#menu-bar-picked").textContent(), "delete")

    // Reopen and verify nested submenu also stays clear of BottomBar and inside [0, 360].
    await trigger.click()
    await page.locator('[data-menu-parent="move"]').waitFor()
    await page.locator('[data-menu-parent="move"]').click()
    const sub = page.locator('[role="menu"]').nth(1)
    await sub.waitFor()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const subRect = await sub.evaluate(el => {
      const r = el.getBoundingClientRect()
      return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }
    })
    assert.ok(subRect.left >= 0 && subRect.right <= 360, `submenu escaped [0, 360]: ${JSON.stringify(subRect)}`)
    assert.ok(subRect.bottom <= rects.bar.top + 0.5, `submenu overlaps BottomBar: ${JSON.stringify(subRect)} bar=${rects.bar.top}`)
    await page.getByRole("menuitem", { name: "Flagged" }).click()
    assert.equal(await page.locator("#menu-bar-picked").textContent(), "flag")
    await context.close()
  })

  // #307: Forced colors distinguish active vs inactive
  await check("#307 Segmented, NavRail, and Tabs keep active state under forced-colors", async () => {
    const { context, page } = await open("/contrast", { forcedColors: "active" })
    const seg = await page.locator("#seg button").evaluateAll(btns => btns.map(b => {
      const s = getComputedStyle(b)
      return { pressed: b.getAttribute("aria-pressed"), bg: s.backgroundColor, fg: s.color }
    }))
    assert.notEqual(seg[0].bg, seg[1].bg, `Segmented active/inactive bg must differ: ${JSON.stringify(seg)}`)
    const rail = await page.locator("#rail button").evaluateAll(btns => btns.map(b => {
      const s = getComputedStyle(b)
      return { current: b.getAttribute("aria-current"), border: s.borderInlineStartColor }
    }))
    assert.notEqual(rail[0].border, rail[1].border, `NavRail active/inactive border must differ: ${JSON.stringify(rail)}`)
    const tabs = await page.locator("#tabs-line [role='tab']").evaluateAll(btns => btns.map(b => {
      const s = getComputedStyle(b)
      return { selected: b.getAttribute("aria-selected"), border: s.borderBottomColor }
    }))
    assert.notEqual(tabs[0].border, tabs[1].border, `Tabs line active/inactive border must differ: ${JSON.stringify(tabs)}`)
    const mark = await page.locator("#tabs-slide [data-tab-mark]").evaluate(el => ({
      bg: getComputedStyle(el).backgroundColor,
      adjust: getComputedStyle(el).forcedColorAdjust,
    }))
    assert.equal(mark.adjust, "none", "TabSlide mark needs forced-color-adjust: none")
    await context.close()
  })

  // #315: PeriodPicker PeriodInline stable Next button X + wrapping at 320px 200%
  await check("#315 PeriodInline keeps Next button X stable from May to September", async () => {
    const { context, page } = await open("/period", { width: 1280, height: 800 })
    const next = page.getByRole("button", { name: "Next month" })
    const xBefore = await next.evaluate(el => Math.round(el.getBoundingClientRect().left))
    for (let i = 0; i < 4; i++) await next.click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const text = await page.locator('#picker [aria-live="polite"]').textContent()
    assert.equal(text.trim(), "September 2026")
    const xAfter = await next.evaluate(el => Math.round(el.getBoundingClientRect().left))
    assert.equal(xAfter, xBefore, `Next button moved from x=${xBefore} to x=${xAfter}`)
    await context.close()
  })
  await check("#315 PeriodInline wraps full September 2026 at 320px 200%", async () => {
    const { context, page } = await open("/period", { width: 320, height: 640, large: true })
    const next = page.getByRole("button", { name: "Next month" })
    for (let i = 0; i < 4; i++) await next.click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    const label = page.locator('#picker span').filter({ hasText: "September 2026" }).first()
    const style = await label.evaluate(el => ({ ws: getComputedStyle(el).whiteSpace, text: el.textContent }))
    assert.equal(style.ws, "normal", "period label should allow wrapping")
    assert.ok(style.text.includes("September 2026"))
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "no horizontal overflow")
    await context.close()
  })

  // #317: FilterBar async OptionsFn + custom Render + ChipLabel
  await check("#317 FilterBar OptionsFn keeps choice and custom facet counts + clears via chip", async () => {
    const { context, page } = await open("/filter")
    assert.ok((await page.locator("#fbar").textContent()).includes("acc-1"), "pre-existing choice kept before options load")
    await page.locator("#load-opts").click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.ok((await page.locator("#fbar").textContent()).includes("Checking"), "loaded option updates chip label")
    await page.getByRole("button", { name: /Filters, 1 on/i }).click()
    await page.locator("#set-range").waitFor()
    await page.locator("#set-range").click()
    await page.getByRole("button", { name: /Apply/i }).click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.ok((await page.getByRole("button", { name: /Filters, 2 on/i }).count()) === 1, "custom facet counts on folded drawer button")
    const rangeChip = page.getByRole("button", { name: /Between 20 to 100/i })
    assert.equal(await rangeChip.count(), 1, "custom facet chip rendered")
    await rangeChip.click()
    await page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))))
    assert.equal(await rangeChip.count(), 0, "dismissing chip clears custom facet")
    await context.close()
  })

  // #318: ExpressionEditor highlights offending span before click
  await check("#318 ExpressionEditor highlights '* ' inside diagnostic button before click", async () => {
    const { context, page } = await open("/expr")
    const btn = page.locator("#expr button").first()
    const mark = btn.locator("mark")
    assert.equal(await mark.count(), 1, "diagnostic should render <mark>")
    assert.equal(await mark.textContent(), "* ", "mark should highlight exact '* ' slice")
    const btnText = await btn.textContent()
    assert.ok(btnText.includes("* ") && btnText.includes("Unexpected operator at end"), `button accessible text missing excerpt or message: ${btnText}`)
    await context.close()
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("batch2a: all browser checks ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
