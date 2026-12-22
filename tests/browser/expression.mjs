// Checks the suggestions of ExpressionEditor in Chromium: that the field keeps the focus while
// the arrow keys move the highlight, that Enter inserts at the caret in place of the word and is
// a new line when nothing is highlighted, that the caret keeps its arrow keys otherwise, that
// Escape and leaving close the list, that the list is a single tab stop, and that a capped list
// says how many variables it hides. SHOTS=<dir> also saves pictures of every mode and width.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-expression-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./expression"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Expression editor</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(route = "/", width = 1280) {
    const context = await browser.newContext({ viewport: { width, height: 800 }, hasTouch: width < 600 })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    const field = page.locator("#editor-draft")
    await field.waitFor()
    return {
      page, field, list: page.getByRole("listbox"), options: page.getByRole("option"), status: page.locator("#editor [role=status]"),
      close: () => context.close(),
      // The highlighted option, by way of the attribute a screen reader follows.
      active: () => page.evaluate(() => {
        const id = document.activeElement.getAttribute("aria-activedescendant")
        return id ? document.getElementById(id).textContent.trim() : ""
      }),
      focused: () => page.evaluate(() => document.activeElement.id),
      caret: () => field.evaluate(el => [el.selectionStart, el.selectionEnd]),
      at: async (text, caret) => {
        await field.fill(text)
        await field.evaluate((el, at) => el.setSelectionRange(at, at), caret)
        await page.keyboard.press("Shift")
      },
      axe: async () => {
        await page.addScriptTag({ content: axeSource })
        await page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
        assert.deepEqual(await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" "))), [], "axe violations")
      },
    }
  }

  const plain = await open()
  await check("with the defaults the variables show before anything is typed", async () => {
    assert.equal(await plain.options.count(), 3)
    await plain.axe()
  })
  await check("Enter is a new line and the arrows move the caret while nothing is highlighted", async () => {
    await plain.field.click()
    await plain.page.keyboard.type("1 + 2")
    await plain.page.keyboard.press("Enter")
    await plain.page.keyboard.type("3 + ")
    await plain.page.keyboard.press("ArrowUp")
    assert.deepEqual(await plain.caret(), [4, 4])
    assert.equal(await plain.active(), "")
    await plain.page.keyboard.press("ArrowDown")
    assert.equal(await plain.field.inputValue(), "1 + 2\n3 + ")
  })
  await check("typing filters, Enter is still a new line until an arrow highlights", async () => {
    await plain.at("", 0)
    await plain.page.keyboard.type("ta")
    assert.equal(await plain.options.count(), 1)
    await plain.page.keyboard.press("Enter")
    assert.equal(await plain.field.inputValue(), "ta\n")
    await plain.page.keyboard.press("Backspace")
    await plain.page.keyboard.press("ArrowDown")
    assert.equal(await plain.active(), "Tax")
    assert.equal(await plain.focused(), "editor-draft")
    await plain.axe()
    await plain.page.keyboard.press("Enter")
    assert.equal(await plain.field.inputValue(), "${tax}")
    assert.deepEqual(await plain.caret(), [6, 6])
    await plain.page.keyboard.press("Control+z")
    assert.equal(await plain.field.inputValue(), "ta")
  })
  await check("the variable replaces the word in the middle of a draft", async () => {
    await plain.at("round(re - 1)", 8)
    await plain.page.keyboard.press("Control+Space")
    assert.match(await plain.active(), /^Revenue/)
    await plain.page.keyboard.press("Enter")
    assert.equal(await plain.field.inputValue(), "round(${revenue} - 1)")
    assert.deepEqual(await plain.caret(), [16, 16])
  })
  await check("a click inserts and leaves the focus and the caret in the field", async () => {
    await plain.at("a +  + b", 4)
    await plain.page.getByRole("option", { name: "Cost" }).click()
    assert.equal(await plain.field.inputValue(), "a + ${cost} + b")
    assert.equal(await plain.focused(), "editor-draft")
    assert.deepEqual(await plain.caret(), [11, 11])
  })
  await check("the list is one tab stop with keys of its own", async () => {
    await plain.at("", 0)
    await plain.page.keyboard.press("Tab")
    assert.equal(await plain.focused(), "editor-variables")
    assert.match(await plain.active(), /^Revenue/)
    await plain.page.keyboard.press("End")
    assert.equal(await plain.active(), "Tax")
    await plain.page.keyboard.press("Tab")
    assert.equal(await plain.focused(), "after")
    await plain.page.keyboard.press("Shift+Tab")
    await plain.page.keyboard.press("Home")
    await plain.page.keyboard.press("ArrowDown")
    await plain.page.keyboard.press("Enter")
    assert.equal(await plain.field.inputValue(), "${cost}")
    assert.equal(await plain.focused(), "editor-draft")
  })
  await plain.close()

  const bare = await open("/bare")
  await check("nothing shows before typing, nor when the caret only moves", async () => {
    assert.equal(await bare.list.count(), 0)
    await bare.axe()
    await bare.field.click()
    await bare.page.keyboard.type("acc")
    assert.equal(await bare.options.count(), 8)
    await bare.page.keyboard.press("ArrowLeft")
    assert.equal(await bare.list.count(), 0)
  })
  await check("a capped list says how many matches it hides", async () => {
    await bare.at("", 0)
    await bare.page.keyboard.type("acc")
    assert.equal((await bare.status.textContent()).trim(), "340 more variables not shown. Type to narrow the list.")
    await bare.axe()
  })
  await check("the bare name replaces the word at the caret", async () => {
    await bare.at("round( - expense)", 6)
    await bare.page.keyboard.type("inc")
    await bare.page.keyboard.press("ArrowDown")
    assert.equal(await bare.active(), "Income")
    await bare.page.keyboard.press("Enter")
    assert.equal(await bare.field.inputValue(), "round(income - expense)")
    assert.deepEqual(await bare.caret(), [12, 12])
    assert.equal(await bare.list.count(), 0)
  })
  await check("variables that arrive later are offered", async () => {
    await bare.at("", 0)
    await bare.page.keyboard.type("bon")
    assert.equal(await bare.options.count(), 1)
  })
  await check("Escape closes the list first and only then reaches the page", async () => {
    assert.equal(await bare.page.locator("#escapes").textContent(), "0")
    await bare.page.keyboard.press("Escape")
    assert.equal(await bare.list.count(), 0)
    assert.equal(await bare.page.locator("#escapes").textContent(), "0")
    await bare.page.keyboard.press("Escape")
    assert.equal(await bare.page.locator("#escapes").textContent(), "1")
  })
  await check("Ctrl+Space opens the list on an empty word, and leaving closes it", async () => {
    await bare.at("", 0)
    await bare.page.keyboard.press("Control+Space")
    assert.equal(await bare.options.count(), 8)
    assert.match(await bare.active(), /^Account 1\b/)
    await bare.page.keyboard.press("Tab")
    assert.equal(await bare.focused(), "editor-variables")
    await bare.page.keyboard.press("Tab")
    assert.equal(await bare.focused(), "after")
    await bare.list.waitFor({ state: "detached" })
  })
  await check("a slow press on a button under the open list is still a click", async () => {
    await bare.at("", 0)
    await bare.page.keyboard.type("acc")
    const after = bare.page.locator("#after"), box = await after.boundingBox()
    await after.evaluate(el => el.addEventListener("click", () => { el.dataset.clicked = "true" }))
    await bare.page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
    await bare.page.mouse.down()
    await bare.page.waitForTimeout(150)
    await bare.page.mouse.up()
    assert.equal(await after.getAttribute("data-clicked"), "true")
    await bare.list.waitFor({ state: "detached" })
  })
  await bare.close()

  const all = await open("/all", 375)
  await check("350 variables scroll in the list, which keeps the highlight in view", async () => {
    assert.equal(await all.options.count(), 350)
    const box = await all.list.boundingBox()
    assert.ok(box.height < 300, "the list is " + box.height + " high")
    await all.list.focus()
    await all.page.keyboard.press("End")
    const last = await all.page.getByRole("option", { name: "Expense" }).boundingBox()
    const now = await all.list.boundingBox()
    assert.ok(last.y >= now.y - 1 && last.y + last.height <= now.y + now.height + 1, JSON.stringify({ last, now }))
    assert.ok(last.height >= 44, "the touch target is " + last.height + " high")
    assert.equal(await all.page.evaluate(() => document.documentElement.scrollWidth), 375)
    await all.axe()
  })
  await all.close()

  for (const [mode, locale] of [["light", "en"], ["dark", "en"], ["contrast", "en"], ["light", "ar"], ["light", "es"]]) {
    for (const width of [375, 1280]) {
      const view = await open(`/bare?mode=${mode}&locale=${locale}`, width)
      await check(`${mode} ${locale} ${width}: readable and inside the page`, async () => {
        await view.field.click()
        await view.page.keyboard.type("round(acc")
        await view.page.keyboard.press("ArrowDown")
        await view.page.keyboard.press("ArrowDown")
        assert.equal(await view.page.evaluate(() => document.documentElement.dir || "ltr"), locale === "ar" ? "rtl" : "ltr")
        assert.ok(await view.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "scrolls sideways")
        await view.axe()
        if (process.env.SHOTS) await view.page.screenshot({ path: join(process.env.SHOTS, `${mode}-${locale}-${width}.png`) })
      })
      await view.close()
    }
  }

  assert.deepEqual(errors, [], "browser errors")
  console.log("Expression editor checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
