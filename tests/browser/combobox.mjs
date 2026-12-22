// Checks the type-ahead fields in Chromium while their options change: the input
// stays in the document with its focus, caret, selection and composition, only
// the list is drawn again, and a half-typed value is never stored.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-combobox-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./combobox"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const rendered = execFileSync("go", ["run", "-tags", "fwdev", "./combobox"], { encoding: "utf8", maxBuffer: 1 << 26 })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const start = '<script src="/exec.js"></script><script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Combobox</title><div id="app"></div>' + start
const files = { "/?ssr": ["text/html", rendered.replace("</body>", () => start + "</body>")], "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[req.url] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []
const only = process.env.ONLY
let page

async function check(name, run) {
  if (only && !name.includes(only)) return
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
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } })

  // Each check starts on a fresh page, so no field remembers another check.
  // With before, the page comes from the server and before runs on the field
  // while the client is still on its way.
  async function open(id, before) {
    await page?.close()
    page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    let release
    if (before) {
      const held = new Promise(done => { release = done })
      await page.route("**/app.wasm", async route => {
        await held
        await route.continue()
      })
    }
    const ready = () => page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.goto(origin + (before ? "/?ssr" : ""))
    if (!before) await ready()
    const input = typeof id === "string" ? page.locator("#" + id) : id(page)
    await input.click()
    // The same element has to stay in the document, and never lose the focus.
    await input.evaluate(el => {
      window.field = el
      window.blurs = 0
      el.addEventListener("blur", () => window.blurs++)
    })
    if (before) {
      await before()
      assert.ok(!await page.evaluate(() => window.__FW_WASM_READY__), "the client started too early")
      release()
      await ready()
      await settle()
    }
    return input
  }
  const settle = () => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
  const state = () => page.evaluate(() => {
    const el = window.field, active = el.getAttribute("aria-activedescendant")
    const list = document.getElementById(el.getAttribute("aria-controls"))
    const option = active ? document.getElementById(active) : null
    return {
      kept: el.isConnected && document.activeElement === el && window.blurs === 0, value: el.value,
      caret: [el.selectionStart, el.selectionEnd], open: el.getAttribute("aria-expanded"),
      options: list ? [...list.querySelectorAll("[role=option]")].map(o => o.innerText.replace("\u2713", "").trim()) : null,
      active: active ? (list?.contains(option) && option.dataset.active === "true" ? option.innerText.trim() : "missing") : "",
    }
  })
  // A person types with a pause between the letters; each one brings new rows.
  const type = text => page.keyboard.type(text, { delay: 150 })
  const inForm = name => p => p.locator(`[data-field=${name}] [role=combobox]`)
  const press = id => page.locator("#" + id).evaluate(el => el.click())
  const text = selector => page.locator(selector).innerText()

  for (const [what, id, wait] of [["rows at once, in a form", inForm("category")], ["rows from a Resource, in a form", inForm("payee"), 200],
    ["rows at once", "name"], ["MultiSelect", "tags"]]) {
    await check(what + ": typing keeps the field, the focus and the open list", async () => {
      await open(id)
      let typed = ""
      for (const letter of "Gre") {
        typed += letter
        await type(letter)
        await page.waitForTimeout(150)
        const s = await state()
        assert.ok(s.kept, `after ${typed}: the field left the document or lost the focus: ${JSON.stringify(s)}`)
        assert.equal(s.value, typed)
        assert.equal(s.open, "true")
      }
      await page.waitForTimeout(wait || 0)
      assert.deepEqual((await state()).options, ["Greens", "Green tea"])
    })
  }

  await check("AllowCustom stores nothing until the text is accepted", async () => {
    for (const name of ["category", "payee"]) {
      await open(inForm(name))
      await type("Groc")
      await page.waitForTimeout(200)
      assert.equal(await text("#saved"), "", "a half-typed value was stored")
      assert.equal(await text(`[data-value=${name}]`), "")
      await type("eries!")
      await page.waitForTimeout(200)
      await page.keyboard.press("Enter")
      assert.equal(await text("#saved"), name + "=Groceries!;")
      assert.equal((await state()).open, "false")
      assert.ok((await state()).kept)
    }
  })

  await check("AllowCustom stores the text once when the field is left", async () => {
    await open(inForm("payee"))
    await type("Corner shop")
    await page.keyboard.press("Tab")
    await settle()
    assert.equal(await text("#saved"), "payee=Corner shop;")
    assert.equal(await page.evaluate(() => window.field.value), "Corner shop")
  })

  await check("The caret and the selection survive new rows", async () => {
    const input = await open("name")
    await type("Grns")
    await input.evaluate(el => el.setSelectionRange(2, 2))
    await type("ee")
    let s = await state()
    assert.equal(s.value, "Greens")
    assert.deepEqual(s.caret, [4, 4])
    assert.deepEqual(s.options, ["Greens"])
    await input.evaluate(el => el.setSelectionRange(1, 3))
    await page.keyboard.press("Delete")
    s = await state()
    assert.equal(s.value, "Gens")
    assert.deepEqual(s.caret, [1, 1])

    await page.goto("about:blank")
    const outside = await open("outside")
    await type("eta")
    await outside.evaluate(el => el.setSelectionRange(1, 3))
    await press("push-b")
    await settle()
    s = await state()
    assert.ok(s.kept)
    assert.deepEqual(s.caret, [1, 3])
    assert.deepEqual(s.options, ["Zeta", "Beta two"])
  })

  await check("An input method can finish a composition while rows change", async () => {
    await open("name")
    const cdp = await context.newCDPSession(page)
    for (const part of ["G", "Gr", "Gre"]) {
      await cdp.send("Input.imeSetComposition", { text: part, selectionStart: part.length, selectionEnd: part.length })
      await page.waitForTimeout(100)
      const s = await state()
      assert.ok(s.kept, "composing " + part + ": " + JSON.stringify(s))
      assert.equal(s.value, part)
    }
    await cdp.send("Input.insertText", { text: "Green" })
    await settle()
    const s = await state()
    assert.equal(s.value, "Green")
    assert.deepEqual(s.options, ["Greens", "Green tea"])
    await cdp.detach()
  })

  await check("The open list stays, with the highlight on the same option", async () => {
    const input = await open("zone")
    await input.fill("")
    await page.keyboard.type("ta")
    await page.keyboard.press("ArrowDown")
    assert.equal((await state()).active, "Beta")
    await page.waitForTimeout(400)
    await page.evaluate(() => {
      window.list = document.getElementById(window.field.getAttribute("aria-controls"))
      window.box = window.list.getBoundingClientRect().toJSON()
    })
    await press("push-b")
    await settle()
    const s = await state()
    assert.ok(s.kept)
    assert.equal(s.value, "ta")
    assert.deepEqual(s.options, ["Zeta", "Beta two"])
    assert.equal(s.active, "Beta two")
    const [same, opacity, before, after] = await page.evaluate(() => [window.list.isConnected, getComputedStyle(window.list).opacity, window.box, window.list.getBoundingClientRect().toJSON()])
    assert.ok(same, "the list itself was drawn again")
    assert.equal(opacity, "1")
    assert.deepEqual([after.x, after.y, after.width], [before.x, before.y, before.width])
    await page.keyboard.press("Enter")
    assert.equal(await text("#zone-value"), "b")
    assert.equal((await state()).value, "Beta two")
    await press("push-none")
    await settle()
    assert.equal((await state()).open, "false")
  })

  await check("An option that leaves the rows stops being active", async () => {
    await open("zone")
    await page.keyboard.press("Control+a")
    await page.keyboard.type("al")
    assert.equal((await state()).active, "Alpha")
    await press("push-b")
    await settle()
    const s = await state()
    assert.equal(s.active, "")
    assert.deepEqual(s.options, [])
    assert.equal(s.value, "al")
  })

  await check("A late answer does not open a list that was closed", async () => {
    await open(inForm("payee"))
    await page.keyboard.type("G")
    await page.keyboard.press("Escape")
    await page.waitForTimeout(250)
    const s = await state()
    assert.ok(s.kept)
    assert.equal(s.open, "false")
    assert.equal(s.value, "")
  })

  await check("MultiSelect keeps typing after a choice", async () => {
    await open("tags")
    await type("Gree")
    await page.keyboard.press("ArrowDown")
    await page.keyboard.press("Enter")
    await settle()
    assert.equal((await text("#tags-value")).split(",").length, 2)
    await type("Gi")
    await page.keyboard.press("Home")
    assert.equal((await state()).active, "Gifts")
    await page.keyboard.press("Enter")
    assert.match(await text("#tags-value"), /^id-Rent,id-Green.*,id-Gifts$/)
    assert.ok((await state()).kept)
  })

  await check("A language switch keeps the field and what is typed", async () => {
    await open("name")
    await type("Gre")
    await press("arabic")
    await settle()
    const s = await state()
    assert.ok(s.kept)
    assert.equal(s.value, "Gre")
    assert.deepEqual(s.options, ["Greens", "Green tea"])
  })

  for (const [id, stored] of [["custom", "#custom-value"], [inForm("category"), "[data-value=category]"], [inForm("payee"), "[data-value=payee]"]]) {
    await check("Text typed before the client starts is stored on leaving: " + stored, async () => {
      await open(id, () => type("Hobby"))
      let s = await state()
      assert.ok(s.kept)
      assert.equal(s.value, "Hobby")
      assert.equal(await text(stored), "")
      await press("arabic") // makes a new list of options
      await settle()
      assert.equal((await state()).value, "Hobby")
      await page.keyboard.press("Tab")
      await settle()
      assert.equal(await text(stored), "Hobby")
      await press("push-b")
      await settle()
      assert.equal((await state()).value, "Hobby")
    })
  }

  for (const [id, left] of [["outside", ""], ["zone", ""], ["tags", "eta"]]) {
    await check("New options keep text typed before the client starts: " + id, async () => {
      await open(id, async () => {
        await page.keyboard.press("Control+a")
        await type("eta")
      })
      await press("push-b")
      await press("arabic")
      await settle()
      const s = await state()
      assert.ok(s.kept)
      assert.equal(s.value, "eta")
      await page.keyboard.press("Tab")
      await settle()
      assert.equal((await state()).value, left)
    })
  }

  await check("A server-rendered field nobody typed in follows its label", async () => {
    await open("zone", async () => {})
    await press("push-b")
    await settle()
    assert.equal((await state()).value, "")
    assert.equal(await text("#zone-value"), "a")
  })

  assert.deepEqual(errors, [], "browser errors")
  console.log("Combobox passed")
} finally {
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
