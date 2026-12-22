// Checks the buttons of a Form in Chromium: that StickyActions keeps them at the lower edge,
// above the safe area and a BottomBar on a page and at the edge of a drawer or a pane, that a
// field reached with Tab is never under them, also with several such forms on a page, that extra buttons do not submit the form and are
// off while it saves, and that a button outside the form submits one without a submit button.
// Set SHOTS to a directory to keep pictures.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-formactions-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./formactions"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Form buttons</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const settle = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 60)))))
  async function open(route, width, height, safeArea = 0) {
    const context = await browser.newContext({ viewport: { width, height }, reducedMotion: "reduce" })
    await context.route(/.*/, r => r.request().url().startsWith(origin) ? r.continue() : r.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    if (safeArea) {
      const cdp = await context.newCDPSession(page)
      await cdp.send("Emulation.setSafeAreaInsetsOverride", { insets: { bottom: safeArea } })
    }
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#rule").waitFor()
    await settle(page)
    return { page, close: () => context.close() }
  }
  const row = page => page.locator("[data-form-actions]")
  const edges = async locator => { const b = await locator.boundingBox(); return { top: b.y, bottom: b.y + b.height, height: b.height } }
  const near = (got, want, what) => assert.ok(Math.abs(got - want) <= 1, `${what}: got ${got}, want ${want}`)
  const fire = async (page, name) => { await page.evaluate(n => window.dispatchEvent(new Event(n)), name); await settle(page) }
  const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, "formactions-" + name + ".png") }) }
  // Tabs forwards through the whole form, then back, and compares each field with the row. The
  // browser brings only the line with the caret of a textarea into view, so that one is compared.
  const tabThrough = async page => {
    await page.locator("#rule-f0").focus()
    const seen = new Set()
    for (const key of ["Tab", "Shift+Tab"]) {
      for (let i = 0; i < 40; i++) {
        const at = await page.evaluate(() => {
          const el = document.activeElement, dock = document.querySelector("[data-form-actions]")
          const r = el.getBoundingClientRect(), d = dock.getBoundingClientRect()
          return { id: el.id, inForm: !!el.closest("#rule"), inRow: dock.contains(el), bottom: el.tagName === "TEXTAREA" ? r.top + parseFloat(getComputedStyle(el).paddingTop) + 1.2 * parseFloat(getComputedStyle(el).fontSize) : r.bottom, dock: d.top }
        })
        if (!at.inForm || at.inRow) break
        seen.add(at.id)
        assert.ok(at.bottom <= at.dock + 0.5, `${key}: ${at.id} ends at ${at.bottom}, under the row at ${at.dock}`)
        await page.keyboard.press(key)
        await settle(page)
      }
      if (key === "Tab") await page.locator("#rule-f15").focus()
    }
    assert.ok(seen.size >= 16, "the walk reached the fields: " + [...seen])
  }
  const axeCheck = async page => {
    await page.evaluate(axeSource)
    const found = await page.evaluate(async () => (await axe.run(document.querySelector("#rule"), { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }

  for (const [width, height] of [[360, 640], [320, 640], [1280, 700]]) {
    const { page, close } = await open("/", width, height)
    await check(`the row is at the lower edge of the page at ${width}`, async () => {
      const edge = width < 768 ? (await edges(page.locator("#bottom"))).top : height
      near((await edges(row(page))).bottom, edge, "the row's lower edge")
      assert.ok((await edges(page.locator("#rule-f15"))).top > height, "the last field is below the screen")
      await shot(page, "page-" + width)
      await page.evaluate(() => window.scrollBy(0, 300))
      await settle(page)
      near((await edges(row(page))).bottom, edge, "the row's lower edge after a scroll")
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
    })
    await check(`a focused field is clear of the row at ${width}`, () => tabThrough(page))
    await check(`the summary stands between the last field and the row at ${width}`, async () => {
      await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
      await settle(page)
      const summary = await edges(page.locator("#summary")), last = await edges(page.locator("#rule-f15"))
      assert.ok(last.bottom <= summary.top && summary.bottom <= (await edges(row(page))).top, "the order at the end of the page")
      await axeCheck(page)
    })
    await fire(page, "fixture-dark")
    await fire(page, "fixture-ar")
    await check(`the row in Arabic at ${width}`, async () => {
      await page.evaluate(() => window.scrollTo(0, 200))
      await settle(page)
      const lefts = await row(page).locator("button").evaluateAll(all => all.map(b => b.getBoundingClientRect()).map(r => ({ top: r.top, left: r.left })))
      assert.ok(lefts[0].left > lefts[1].left || lefts[0].top < lefts[1].top, "the first button is on the right")
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width)
      await axeCheck(page)
      await shot(page, "page-ar-dark-" + width)
    })
    await close()
  }

  await check("the buttons are above the safe area, with and without a BottomBar", async () => {
    for (const width of [360, 1280]) {
      const plain = await open("/", width, 640), safe = await open("/", width, 640, 34)
      const submit = page => edges(row(page).locator('button[type="submit"]'))
      const before = (await submit(plain.page)).bottom
      near((await submit(safe.page)).bottom, before - 34, `the submit button at ${width}`)
      near((await edges(row(safe.page))).bottom, width < 768 ? (await edges(safe.page.locator("#bottom"))).top : 640, `the row at ${width}`)
      await tabThrough(safe.page)
      await plain.close()
      await safe.close()
    }
  })

  await check("focusing a button of the row does not move the page", async () => {
    const { page, close } = await open("/", 360, 640)
    await page.evaluate(() => window.scrollTo(0, 200))
    for (const name of ["Not now", "Submit"]) {
      await page.getByRole("button", { name }).focus()
      await settle(page)
      assert.equal(await page.evaluate(() => window.scrollY), 200, name)
    }
    await close()
  })

  await check("nothing pins on a landscape phone", async () => {
    const { page, close } = await open("/", 720, 360)
    assert.equal(await row(page).evaluate(el => getComputedStyle(el).position), "static")
    assert.ok((await edges(row(page))).top > 360, "the row is at the end of the form")
    await page.locator("#rule-f0").focus()
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press("Tab")
      await settle(page)
      const field = await edges(page.locator(":focus"))
      assert.ok(field.bottom <= (await edges(page.locator("#bottom"))).top + 0.5, "a field is under the bar")
    }
    await close()
  })

  for (const route of ["/drawer", "/pane"]) {
    await check(`the row is at the lower edge of what scrolls in ${route}, not above a BottomBar`, async () => {
      const { page, close } = await open(route, 360, 640)
      const scroller = await page.locator("#rule").evaluateHandle(el => {
        do el = el.parentElement
        while (!["auto", "scroll"].includes(getComputedStyle(el).overflowY))
        return el
      })
      const bottom = () => scroller.evaluate(el => el.getBoundingClientRect().top + el.clientTop + el.clientHeight)
      assert.ok(await scroller.evaluate(el => el.scrollHeight > el.clientHeight + 200), "it scrolls")
      near((await edges(row(page))).bottom, await bottom(), "the row's lower edge")
      await shot(page, route.slice(1))
      await scroller.evaluate(el => { el.scrollTop = 200 })
      await settle(page)
      near((await edges(row(page))).bottom, await bottom(), "the row's lower edge after a scroll")
      await tabThrough(page)
      await close()
    })
  }

  // The room that the page keeps for the highest visible row, over the bar and a small gap.
  const room = page => page.evaluate(() => ({
    padding: parseFloat(getComputedStyle(document.documentElement).scrollPaddingBottom),
    rows: [...document.querySelectorAll("[data-form-actions]")].map(el => el.getBoundingClientRect().height),
    bar: document.getElementById("bottom").getBoundingClientRect().height,
  }))
  const keepsRoom = async (page, want, what) => {
    const { padding, rows, bar } = await room(page)
    assert.equal(rows.filter(Boolean).length, want, what + ": visible rows")
    const over = padding - bar - Math.max(...rows)
    assert.ok(over >= 0 && over <= 16, `${what}: the page keeps ${padding}, the rows are ${rows} over a bar of ${bar}`)
  }
  await check("a sticky form in a hidden tab does not take the room of the one in view", async () => {
    const { page, close } = await open("/tabs", 360, 640)
    await keepsRoom(page, 1, "at first")
    for (const name of ["Second", "First"]) {
      await page.evaluate(() => window.scrollTo(0, 0))
      await page.getByRole("tab", { name }).click()
      await settle(page)
      await keepsRoom(page, 1, name)
    }
    await tabThrough(page)
    await close()
  })
  for (const [gone, left] of [["first", "second"], ["second", "first"]]) {
    await check(`two sticky forms keep the room of the higher row, and removing the ${gone} keeps that of the other`, async () => {
      const { page, close } = await open("/two", 360, 640)
      const { rows } = await room(page)
      assert.ok(rows[1] > rows[0] + 20, "the rows have different heights: " + rows)
      await keepsRoom(page, 2, "both")
      await fire(page, "resize")
      await keepsRoom(page, 2, "both after a resize")
      await fire(page, "fixture-" + gone)
      await keepsRoom(page, 1, `only the ${left}`)
      await fire(page, "fixture-" + gone)
      await keepsRoom(page, 2, "both again")
      await close()
    })
  }

  await check("extra buttons do not submit, and are off while the form saves", async () => {
    const { page, close } = await open("/", 1280, 700)
    const later = page.getByRole("button", { name: "Not now" }), cancel = page.getByRole("button", { name: "Cancel" })
    const count = id => page.locator("#" + id).textContent()
    await later.click()
    await later.press("Enter")
    assert.deepEqual([await count("later"), await count("saves")], ["2", "0"])
    await page.locator("#rule-f0").press("Enter")
    await settle(page)
    assert.deepEqual([await count("later"), await count("saves")], ["2", "1"], "Enter in a field submits with Submit")
    assert.deepEqual([await later.isDisabled(), await cancel.isDisabled()], [true, false], "while it saves")
    await fire(page, "fixture-saved")
    await page.waitForFunction(() => !document.querySelector('#rule button[type="submit"]').disabled)
    assert.equal(await later.isDisabled(), false, "after the save")
    await close()
  })

  await check("a button in the drawer's footer submits a form without one of its own", async () => {
    const { page, close } = await open("/footer", 360, 640)
    assert.equal(await page.locator("#rule button[type=submit]").count(), 0)
    assert.equal(await row(page).count(), 0)
    await page.getByRole("button", { name: "Save rule" }).click()
    await page.waitForFunction(() => document.getElementById("saves").textContent === "1")
    await fire(page, "fixture-saved")
    await page.waitForFunction(() => !document.getElementById("rule-f0").disabled)
    await page.locator("#rule-f0").press("Enter")
    await page.waitForFunction(() => document.getElementById("saves").textContent === "2")
    await close()
  })

  await check("a refused field is clear of the row, and a failed save gives the focus back", async () => {
    const { page, close } = await open("/", 360, 640)
    const save = async (button, answer) => {
      await button.click()
      await settle(page)
      await fire(page, answer)
    }
    const submit = page.locator('#rule button[type="submit"]')
    await save(submit, "fixture-refused")
    await page.waitForFunction(() => document.activeElement.id === "rule-f14")
    await settle(page)
    const message = await edges(page.getByText("Taken.", { exact: true }))
    assert.ok(message.bottom <= (await edges(row(page))).top, "the message is under the row")
    await page.locator("#rule-f14").fill("Other")
    await save(submit, "fixture-failed")
    await page.waitForFunction(() => document.activeElement.type === "submit")
    assert.ok((await edges(page.getByRole("alert"))).top >= 0, "the message is off screen")
    await page.goto(origin + "/#/footer")
    const outside = page.getByRole("button", { name: "Save rule" })
    await save(outside, "fixture-failed")
    await page.getByRole("alert").waitFor()
    assert.equal(await outside.evaluate(el => el === document.activeElement), true, "the footer's button lost the focus")
    await close()
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Form button checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
