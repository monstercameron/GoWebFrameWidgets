// Checks the options of RadioGroup, CheckboxGroup and a form's radio field in Chromium's accessibility tree: an
// option is named after its label only and its description is read once, as the description,
// also when a live option gains and loses one. Also that the description is drawn without
// overflow, that a click on it chooses the option, and axe in every colour mode.
// Required and invalid groups: the role, name, description and states Chromium computes.
// Set SCREENSHOTS to a folder to keep pictures of the page.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { createRequire } from "node:module"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-radio-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./radio"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Choice groups</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

const long = "A first $1,000, then every debt but the house, then savings that cover three to six months of expenses."
const described = [["All debts first", long], ["Both at once", "Half to debts and half to savings."], ["No plan", ""], ["Linked accounts", "Needs a linked account."]]
const groups = [["radio-cards", "radio"], ["check-cards", "checkbox"], ["radio-stack", "radio"], ["check-stack", "checkbox"], ["radio-columns", "radio"], ["form-split", "radio"]]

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
  async function open(width, route, options = {}) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce", ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#radio-cards").waitFor()
    return { context, page, cdp: await context.newCDPSession(page) }
  }
  // accessible is the name and description Chromium computes for each input of a group.
  async function accessible(cdp, group, role) {
    const { root } = await cdp.send("DOM.getDocument")
    const { nodeId } = await cdp.send("DOM.querySelector", { nodeId: root.nodeId, selector: "#" + group })
    const { nodes } = await cdp.send("Accessibility.queryAXTree", { nodeId, role })
    return nodes.map(n => [n.name?.value ?? "", n.description?.value ?? ""])
  }

  // state is what Chromium computes for one element: role, name, description, required and invalid.
  async function state(cdp, id) {
    const { root } = await cdp.send("DOM.getDocument")
    const { nodeId } = await cdp.send("DOM.querySelector", { nodeId: root.nodeId, selector: "#" + id })
    const { nodes } = await cdp.send("Accessibility.getPartialAXTree", { nodeId, fetchRelatives: false })
    const [node] = nodes
    const property = name => node.properties?.find(p => p.name === name)?.value.value
    return { role: node.role.value, name: node.name.value, description: node.description?.value ?? "", required: property("required") ?? false, invalid: property("invalid") ?? "false" }
  }

  const { page, cdp, context } = await open(1280, "/ltr/light/md")
  await check("a required radio group is a radiogroup with the required and invalid states", async () => {
    assert.deepEqual(await state(cdp, "radio-required"), { role: "radiogroup", name: "Account required", description: "Choose an account.", required: true, invalid: "true" })
    assert.deepEqual(await state(cdp, "radio-optional"), { role: "radiogroup", name: "Radio radio-optional", description: "", required: false, invalid: "false" })
  })
  await check("a radio is not marked invalid, which its role does not support", async () => {
    assert.equal(await page.locator('input[type="radio"][aria-invalid]').count(), 0)
  })
  await check("a required group says so in its name, or in its description when AriaLabel names it", async () => {
    assert.deepEqual(await state(cdp, "check-required"), { role: "group", name: "Days required", description: "Choose a day.", required: false, invalid: "false" })
    assert.deepEqual(await state(cdp, "check-renamed"), { role: "group", name: "Days to deliver", description: "required", required: false, invalid: "false" })
    assert.deepEqual(await state(cdp, "fieldset-required"), { role: "group", name: "Delivery address", description: "Enter the street. required", required: false, invalid: "false" })
    assert.equal(await page.locator("fieldset:not([role])[aria-required], fieldset:not([role])[aria-invalid]").count(), 0)
  })
  await check("each box of an invalid checkbox group is marked invalid", async () => {
    assert.equal((await state(cdp, "check-required-0")).invalid, "true")
  })
  await check("a refused tag marks the text field invalid and draws the border of its box, which has no role", async () => {
    const border = () => page.locator("#tags").evaluate(el => getComputedStyle(el).borderTopColor)
    const calm = await border()
    await page.locator("#tags-field").fill("x")
    await page.keyboard.press("Enter")
    await page.locator('#tags[data-invalid="true"]').waitFor()
    assert.notEqual(await border(), calm)
    assert.equal(await page.locator("#tags").getAttribute("aria-invalid"), null)
    assert.equal(await page.locator("#tags-field").getAttribute("aria-invalid"), "true")
  })
  for (const [group, role] of groups) {
    await check(`${group}: options are named after the label and described once`, async () => {
      const got = await accessible(cdp, group, role)
      assert.deepEqual(got.filter(([name]) => name !== "Select all"), described)
    })
  }
  await check("an option is found by its label", async () => {
    await page.locator("#radio-cards").getByRole("radio", { name: "Both at once", exact: true }).check()
    assert.equal(await page.locator("#radio-cards-1").isChecked(), true)
  })
  await check("an aria-label among the option's own attributes is kept", async () => {
    assert.deepEqual(await accessible(cdp, "radio-named", "radio"), [["Visible, renamed", "Told apart by its attributes."]])
  })
  for (const group of ["radio-live-cards", "radio-live-stack"]) {
    await check(`${group}: a live option gains and loses its description`, async () => {
      assert.deepEqual(await accessible(cdp, group, "radio"), [["Live option", ""]])
      await page.locator("#describe").click()
      await page.locator(`#${group}-0-desc`).waitFor()
      assert.deepEqual(await accessible(cdp, group, "radio"), [["Live option", "Described now."]])
      await page.locator("#undescribe").click()
      await page.locator(`#${group}-0-desc`).waitFor({ state: "detached" })
      assert.deepEqual(await accessible(cdp, group, "radio"), [["Live option", ""]])
    })
  }
  await check("a click on the description chooses the option", async () => {
    for (const [group] of groups) {
      await page.locator(`#${group}-0-desc`).click()
      assert.equal(await page.locator(`#${group}-0`).isChecked(), true, group)
    }
  })
  await check("the arrow keys move the choice", async () => {
    await page.locator("#radio-cards-0").focus()
    await page.keyboard.press("ArrowDown")
    assert.equal(await page.evaluate(() => document.activeElement.id), "radio-cards-1")
    assert.equal(await page.locator("#radio-cards-1").isChecked(), true)
  })
  await context.close()

  for (const width of [320, 375, 1280]) {
    for (const [direction, mode, size] of [["ltr", "light", "md"], ["ltr", "dark", "sm"], ["ltr", "contrast", "lg"], ["rtl", "light", "md"]]) {
      await check(`${width}px ${direction} ${mode} ${size}: marks keep their size, text starts at one edge, axe`, async () => {
        const { page, context } = await open(width, `/${direction}/${mode}/${size}`)
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true, "the page scrolls sideways")
        for (const [group] of groups) {
          const marks = await page.locator(`#${group} input`).evaluateAll(all => all.map(el => {
            const box = el.getBoundingClientRect()
            return [box.width, box.height, parseFloat(getComputedStyle(el).height)].map(n => Math.round(n * 10) / 10)
          }))
          for (const [w, h] of marks) assert.equal(w, h, `${group} has a squeezed mark: ${JSON.stringify(marks)}`)
          const starts = await page.locator(`#${group}-0-desc`).evaluate((el, rtl) => {
            const edge = n => { const r = document.createRange(); r.selectNodeContents(n); const b = r.getBoundingClientRect(); return rtl ? b.right : b.left }
            const label = el.parentElement.firstElementChild
            return [edge(el), edge(label), el.getBoundingClientRect().top - label.getBoundingClientRect().bottom, el.getBoundingClientRect().height]
          }, direction === "rtl")
          assert.ok(Math.abs(starts[0] - starts[1]) < 2, `${group}: description starts at ${starts[0]}, label at ${starts[1]}`)
          assert.ok(starts[2] >= -1 && starts[3] > 0, `${group}: the description is not below its label: ${starts}`)
        }
        await page.addScriptTag({ content: axeSource }).catch(() => page.evaluate(axeSource))
        const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
        assert.deepEqual(found, [], "axe violations")
        if (process.env.SCREENSHOTS) await page.screenshot({ path: join(process.env.SCREENSHOTS, `${width}-${direction}-${mode}-${size}.png`), fullPage: true })
        await context.close()
      })
    }
  }

  assert.deepEqual(errors, [], "browser errors")
  console.log("Choice group checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
