// Checks nested records in Chromium: the buttons of a DataTable with SubRows and the links
// and menus in its rows with the keyboard, the indented phone layout in both directions, the
// windowed table, the links in a Tree, and axe in every colour mode.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-nested-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./nested"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Nested records</title><div id="app"></div><script src="/exec.js"></script>' +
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
  const context = await browser.newContext({ viewport: { width: 320, height: 700 } })
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  page.on("pageerror", e => errors.push(e.message))
  async function open(width, route = "/", options = {}) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("main h1").waitFor()
    await page.addScriptTag({ content: axeSource })
    return { context, page }
  }
  const press = (page, name) => page.getByRole("button", { name, exact: true }).click()
  const names = page => page.locator("#spend tbody tr").evaluateAll(rows => rows.map(r => ".".repeat(Number(r.dataset.level)) + r.querySelector("a").textContent))
  const focused = page => page.evaluate(() => document.activeElement.getAttribute("aria-label") || document.activeElement.textContent)
  const sideways = page => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  const axeCheck = async page => {
    await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
    const found = await page.evaluate(async () => (await axe.run(document.querySelector("#spend, #accounts"), { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
    assert.deepEqual(found, [], "axe violations")
  }
  const shoot = async (page, name) => {
    if (!process.env.SHOTS) return
    await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
    await page.screenshot({ path: join(process.env.SHOTS, name + ".png"), fullPage: true })
  }

  const wide = await open(1280)
  const w = wide.page
  await check("a parent's button is pressed with the keyboard and keeps the focus", async () => {
    const food = w.getByRole("button", { name: "Rows in Food (2)" })
    assert.equal(await food.getAttribute("aria-expanded"), "false")
    await food.focus()
    await w.keyboard.press("Enter")
    assert.equal(await food.getAttribute("aria-expanded"), "true")
    assert.equal(await focused(w), "Rows in Food (2)")
    assert.equal(await w.locator("#opened").textContent(), "food:true", "the row's own Enter ran as well")
    await w.keyboard.press("Space")
    await w.keyboard.press("Space")
    assert.deepEqual(await names(w), ["Food", ".Groceries", ".Eating out", "Rent", "Getting around", ".Fuel", ".Repairs"])
  })
  await check("Tab walks through every control of a nested row, in order", async () => {
    const seen = []
    for (let i = 0; i < 6; i++) {
      await w.keyboard.press("Tab")
      seen.push(await focused(w))
    }
    assert.equal(seen[0], "Food")
    assert.equal(seen[1], "Actions for Food")
    assert.match(seen[2], /^.*Groceries/, "the clickable row")
    assert.equal(seen[3], "Select Groceries")
    assert.equal(seen[4], "Rows in Groceries (2)")
    assert.equal(seen[5], "Groceries")
  })
  await check("Enter on a menu in a clickable row opens the menu", async () => {
    await w.getByRole("button", { name: "Actions for Eating out" }).focus()
    await w.keyboard.press("Enter")
    await w.getByRole("menuitem", { name: "Edit" }).waitFor()
    await w.keyboard.press("Enter")
    assert.equal(await w.locator("#done").textContent(), "edit:eating")
  })
  await check("Enter on the row itself still opens it", async () => {
    await w.locator("#spend tbody tr").nth(3).focus()
    await w.keyboard.press("Enter")
    assert.equal(await w.locator("#opened").textContent(), "row:rent")
  })
  await check("each level starts further in, and names of one level line up", async () => {
    const x = async name => (await w.getByRole("link", { name, exact: true }).boundingBox()).x
    const [food, rent, groceries, eating] = [await x("Food"), await x("Rent"), await x("Groceries"), await x("Eating out")]
    assert.ok(Math.abs(food - rent) < 1 && Math.abs(groceries - eating) < 1, JSON.stringify({ food, rent, groceries, eating }))
    assert.ok(groceries - food > 16, "the indent is " + (groceries - food))
  })
  await check("a nested row tells assistive technology which row it is in, and roles are valid", async () => {
    assert.match(await w.locator("#spend tbody tr").nth(1).innerText(), /in Food/)
    assert.equal(await w.locator("#spend [aria-level], #spend tr[aria-expanded]").count(), 0)
    await axeCheck(w)
  })
  await check("a link in a nested row opens in a new tab with the modifier", async () => {
    const [tab] = await Promise.all([wide.context.waitForEvent("page"), w.getByRole("link", { name: "Fuel" }).click({ modifiers: ["ControlOrMeta"] })])
    await tab.waitForURL(/category\/fuel/)
    await tab.close()
  })
  for (const mode of ["light", "dark", "contrast"]) {
    await check("axe in " + mode, async () => {
      await press(w, mode)
      await axeCheck(w)
      await shoot(w, "wide-" + mode)
    })
  }
  await check("a search shows a match below its parents and clearing it restores the list", async () => {
    await w.getByRole("searchbox").fill("farmers")
    assert.deepEqual(await names(w), ["Food", ".Groceries", "..Farmers market"])
    await w.getByRole("searchbox").fill("")
    assert.equal((await names(w)).length, 7)
  })
  await wide.context.close()

  for (const width of [320, 375]) {
    const phone = await open(width, "/", { hasTouch: true, isMobile: true })
    const p = phone.page
    await check(`at ${width}px rows stack, nested ones are indented as a whole, and nothing scrolls sideways`, async () => {
      await p.getByRole("button", { name: "Rows in Food (2)" }).tap()
      await p.getByRole("button", { name: "Rows in Groceries (2)" }).tap()
      assert.deepEqual(await names(p), ["Food", ".Groceries", "..Farmers market", "..Supermarket", ".Eating out", "Rent", "Getting around", ".Fuel", ".Repairs"])
      assert.equal(await sideways(p), 0)
      const row = i => p.locator("#spend tbody tr").nth(i)
      const label = i => row(i).locator('[data-nest="value"]').first().evaluate(el => { const r = document.createRange(); r.selectNodeContents(el); const s = getComputedStyle(el); return el.getBoundingClientRect().left + parseFloat(s.paddingLeft) })
      assert.ok(await label(1) > await label(0) && await label(2) > await label(1), "the values are indented with their row")
      const name = await row(1).getByRole("link").boundingBox()
      assert.ok(Math.abs(name.x - await label(1)) < 2, `the values start at ${await label(1)}, the name at ${name.x}`)
      assert.equal(await row(1).locator('[data-nest="name"]').evaluate(el => getComputedStyle(el, "::before").content), "none")
    })
    await check(`at ${width}px the button is a full touch target`, async () => {
      const box = await p.getByRole("button", { name: "Rows in Groceries (2)" }).boundingBox()
      assert.ok(box.width >= 44 && box.height >= 44, JSON.stringify(box))
    })
    await check(`axe at ${width}px`, async () => {
      await axeCheck(p)
      for (const mode of ["light", "dark", "contrast"]) {
        await press(p, mode)
        await shoot(p, `phone-${width}-${mode}`)
      }
      await press(p, "light")
    })
    await check(`right to left at ${width}px`, async () => {
      await press(p, "ar")
      await p.waitForFunction(() => document.documentElement.dir === "rtl")
      assert.equal(await sideways(p), 0)
      const right = async i => { const b = await p.locator("#spend tbody tr").nth(i).getByRole("link").boundingBox(); return b.x + b.width }
      assert.ok(await right(1) < await right(0) && await right(2) < await right(1), "the indent is on the starting side")
      await axeCheck(p)
      await shoot(p, `phone-${width}-ar`)
    })
    await phone.context.close()
  }

  const rtl = await open(1280)
  await press(rtl.page, "ar")
  await check("a closed parent points to the left in a right-to-left locale", async () => {
    await rtl.page.waitForFunction(() => document.documentElement.dir === "rtl")
    assert.equal(await rtl.page.locator("#spend tbody [data-point]").first().getAttribute("data-point"), "left")
    await shoot(rtl.page, "wide-ar")
  })
  await rtl.context.close()

  for (const options of [{}, { hasTouch: true, isMobile: true }]) {
    const win = await open(options.isMobile ? 375 : 1280, "/window", options)
    await check("a windowed table keeps its fixed row height with the buttons in it", async () => {
      await win.page.getByRole("button", { name: "Rows in Food (2)" }).click()
      const heights = await win.page.locator("#spend tbody tr[data-level]").evaluateAll(rows => rows.map(r => Math.round(r.getBoundingClientRect().height)))
      assert.ok(heights.every(v => v === 44), "row heights " + heights)
      assert.equal(await win.page.locator("#spend table").getAttribute("aria-rowcount"), "9")
      await shoot(win.page, options.isMobile ? "window-phone" : "window")
    })
    await win.context.close()
  }

  const trees = await open(375, "/tree")
  const t = trees.page
  const item = name => t.getByRole("treeitem", { name })
  await check("the arrow keys move between plain nodes and links in one tab stop", async () => {
    await item(/^Bank/).focus()
    assert.equal(await t.locator('[role="treeitem"][tabindex="0"]').count(), 1)
    const seen = []
    for (const key of ["ArrowRight", "ArrowDown", "ArrowRight", "ArrowRight", "ArrowLeft", "End", "ArrowUp", "ArrowUp", "Home"]) {
      await t.keyboard.press(key)
      seen.push(await t.evaluate(() => document.activeElement.dataset.node))
    }
    assert.deepEqual(seen, ["daily", "saving", "saving", "trip", "saving", "cash", "trip", "saving", "bank"])
    await t.keyboard.press("t")
    assert.equal(await t.evaluate(() => document.activeElement.dataset.node), "trip")
  })
  await check("a node is read with its second line and amount, and the current page is marked", async () => {
    assert.equal(await item("Daily Ends in 4401 $1210").getAttribute("aria-current"), "page")
    assert.equal(await item(/^Savings/).getAttribute("aria-selected"), null)
    await axeCheck(t)
    for (const mode of ["light", "dark", "contrast"]) {
      await press(t, mode)
      await axeCheck(t)
      await shoot(t, "tree-" + mode)
    }
    assert.equal(await sideways(t), 0)
  })
  await check("the triangle of a link closes its branch and does not follow it", async () => {
    await item(/^Savings/).locator("[data-point]").click()
    assert.equal(await item(/^Savings/).getAttribute("aria-expanded"), "false")
    assert.match(t.url(), /#\/tree$/)
  })
  await check("Enter follows a link and does not select it", async () => {
    await item(/^Savings/).focus()
    const [tab] = await Promise.all([trees.context.waitForEvent("page"), t.keyboard.press("ControlOrMeta+Enter")])
    await tab.close()
    assert.equal(await t.locator("#opened").textContent(), "")
    await t.keyboard.press("Enter")
    await t.locator("#category").waitFor()
    assert.equal(await t.locator("#category").textContent(), "saving")
  })
  await trees.context.close()

  assert.deepEqual(errors, [], "browser errors")
  console.log("Nested record checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
