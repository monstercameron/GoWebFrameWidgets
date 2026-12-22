// Checks ChangeReview in Chromium: that a checkbox is named by its change and described by the
// values before and after in words, that one press leaves a change out and the apply button
// counts, that a change with a problem has no checkbox, that a new list keeps the answers and
// the focus, that a button that becomes disabled hands its focus to the group, and that the
// widget fits and passes axe from 320px up, in every colour mode, in English and Arabic.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-changereview-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./changereview"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Change review</title><div id="app"></div><script src="/exec.js"></script>' +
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
  async function open(route, viewport, touch = false) {
    const context = await browser.newContext({ viewport, hasTouch: touch, isMobile: touch, reducedMotion: "reduce" })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#review").waitFor()
    return { context, page }
  }

  const { context, page } = await open("/en/light", { width: 1280, height: 800 })
  const status = page.locator("#review [role=status]")
  const yes = name => page.getByRole("checkbox", { name, exact: true })
  const button = name => page.getByRole("button", { name, exact: true })
  const text = id => page.locator("#" + id).textContent()
  const focused = () => page.evaluate(() => document.activeElement.id)

  await check("the title names the checkbox, and words for before and after describe it", async () => {
    const tree = await context.newCDPSession(page)
    const { nodes } = await tree.send("Accessibility.getFullAXTree")
    const box = nodes.find(n => n.role?.value === "checkbox" && n.name.value === "Shell, 18.12")
    assert.ok(box, "no checkbox named after the title")
    assert.equal(box.description.value.replace(/\s+/g, " ").trim(), "Category Before: Travel After: Fuel Note Before: empty After: A long note about the quarterly reimbursement of the company car, card 204")
  })
  await check("a change with a problem is shown without a checkbox", async () => {
    assert.equal(await page.getByRole("checkbox").count(), 3)
    assert.equal(await page.getByText("This record was deleted", { exact: false }).isVisible(), true)
    const [mark, box] = await Promise.all([page.getByText("Rent, 01.12").boundingBox(), page.getByText("Lidl, 02.12").boundingBox()])
    assert.ok(Math.abs(mark.x - box.x) < 1, `the titles start at ${mark.x} and ${box.x}`)
  })
  await check("one press leaves a change out, by mouse and by keyboard, and the button counts", async () => {
    await button("Make 3 changes").waitFor()
    await yes("Shell, 18.12").click()
    await button("Make 2 changes").waitFor()
    assert.equal(await status.textContent(), "2 of 3 chosen")
    assert.equal(await text("excluded"), "gone,shell")
    await yes("Aldi, 19.12").focus()
    await page.keyboard.press("Space")
    await button("Make 1 change").waitFor()
    assert.equal(await page.evaluate(() => document.activeElement.getAttribute("aria-checked")), "false")
  })
  await check("Tab reaches the changes, then Reject all, then the apply button", async () => {
    const stops = []
    for (let i = 0; i < 4; i++) {
      await page.keyboard.press("Tab")
      stops.push(await page.evaluate(() => document.activeElement.innerText.replace(/^\u2713/, "").trim()))
    }
    assert.deepEqual(stops, ["Shell, 18.12", "Lidl, 02.12", "Reject all", "Make 1 change"])
  })
  await check("applying the last change leaves the focus in the group, and the button disabled", async () => {
    await page.keyboard.press("Enter")
    assert.equal(await text("log"), "apply:lidl")
    assert.equal(await button("Make 0 changes").isDisabled(), true)
    assert.equal(await focused(), "review")
    assert.equal(await yes("Lidl, 02.12").count(), 0)
  })
  await check("a change that comes back keeps its answer", async () => {
    await page.locator("#again").click()
    assert.equal(await yes("Shell, 18.12").getAttribute("aria-checked"), "false")
    assert.equal(await yes("Lidl, 02.12").getAttribute("aria-checked"), "true")
  })
  await check("a new list leaves the focus on the checkbox it is on", async () => {
    await yes("Lidl, 02.12").focus()
    await page.evaluate(() => document.querySelector("#again").click())
    assert.match(await page.evaluate(() => document.activeElement.textContent), /Lidl/)
  })
  await check("Reject all empties the list, says so and keeps the focus in the group", async () => {
    await button("Reject all").focus()
    await page.keyboard.press("Enter")
    assert.equal(await text("log"), "reject")
    await page.getByText("No changes to review").waitFor()
    assert.equal(await focused(), "review")
    assert.equal(await button("Reject all").isDisabled(), true)
  })
  await context.close()

  for (const locale of ["en", "ar"]) {
    for (const mode of ["light", "dark", "contrast"]) {
      for (const width of [320, 375, 1280]) {
        await check(`${locale}, ${mode}, ${width}px: fits, and axe finds nothing`, async () => {
          const { context, page } = await open(`/${locale}/${mode}`, { width, height: 800 }, width < 1280)
          await page.getByRole("checkbox").nth(1).click()
          await page.mouse.move(0, 0)
          assert.equal(await page.evaluate(() => document.documentElement.dir || "ltr"), locale === "ar" ? "rtl" : "ltr")
          assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways")
          const spill = await page.evaluate(() => { const box = document.querySelector("#review").getBoundingClientRect(); return [...document.querySelectorAll("#review *")].filter(e => { const r = e.getBoundingClientRect(); return r.width > 1 && (r.left < box.left - 1 || r.right > box.right + 1) }).map(e => e.outerHTML.slice(0, 120)) })
          assert.deepEqual(spill, [], "outside the widget")
          if (width < 1280) {
            const small = await page.locator("#review button").evaluateAll(b => b.map(x => x.getBoundingClientRect().height).filter(y => y < 43.5))
            assert.deepEqual(small, [], "touch targets")
          }
          if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `${locale}-${mode}-${width}.png`) })
          await page.addScriptTag({ content: axeSource })
          const found = await page.evaluate(async () => (await axe.run("#review", { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html + " " + n.failureSummary).join(" ")))
          assert.deepEqual(found, [], "axe violations")
          await context.close()
        })
      }
    }
  }

  assert.deepEqual(errors, [], "browser errors")
  console.log("Change review checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
