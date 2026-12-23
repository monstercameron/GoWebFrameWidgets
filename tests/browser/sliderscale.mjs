// Checks the room a Slider and a RangeSlider take in Chromium: without marks the track
// follows the label directly, with marks there is only room for their text, on their
// side; the marks stay clear of the track, at their values, on both axes; and neither
// the spacing scale, a finger nor the focus ring brings the gap back. With SHOTS=<dir>
// it also writes screenshots.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-sliderscale-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./sliderscale"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Slider scale</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const policy = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'"
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": policy })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []


// The boxes of one slider: its field, head, tracks and marks.
const measure = (page, id) => page.evaluate(id => {
  const inputs = [...document.querySelectorAll(`input#${id}, input#${id}-low, input#${id}-high`)]
  const wrap = inputs[0].parentElement, field = wrap.parentElement
  const box = e => { const { top, bottom, left, right, width, height } = e.getBoundingClientRect(); return { text: e.textContent, top, bottom, left, right, width, height } }
  const bar = wrap.querySelector(":scope > [aria-hidden]")
  return {
    field: box(field), head: box(field.firstElementChild), wrap: box(wrap), inputs: inputs.map(box), bar: bar && box(bar),
    marks: [...wrap.querySelectorAll(":scope > div > span")].map(box),
    line: parseFloat(getComputedStyle(document.documentElement).fontSize) * 0.75 * 1.5,
  }
}, id)
const near = (got, want, what, by = 1) => assert.ok(Math.abs(got - want) <= by, `${what}: got ${got}, want ${want}`)

async function check(page, name, touch, rtl) {
  const track = touch ? 44 : 16
  const plain = await measure(page, "plain")
  near(plain.inputs[0].height, track, name + ": track height")
  near(plain.wrap.height, track, name + ": a slider without marks is as tall as its track")
  near(plain.inputs[0].top - plain.head.bottom, 4, name + ": gap between label and track")
  near(plain.field.bottom, plain.inputs[0].bottom, name + ": room below the track")

  const marked = await measure(page, "marked")
  near(marked.wrap.height, track + marked.line + 4, name + ": marks add one line of their text and a small gap")
  near(marked.field.bottom, marked.inputs[0].bottom, name + ": no room below a marked track")

  for (const id of ["marked", "wrapped", "pair-marked"]) {
    const s = await measure(page, id)
    assert.equal(s.marks.length, 3, `${name} ${id}: marks`)
    for (const m of s.marks) {
      assert.ok(m.top >= s.head.bottom, `${name} ${id}: ${m.text} runs into the label`)
      // The ring stands 4 px off the track; it stays clear of the marks too.
      assert.ok(m.bottom <= (s.bar || s.inputs[0]).top - 3.5, `${name} ${id}: ${m.text} runs into the track or its ring`)
    }
    for (const [i, share] of [0, 0.25, 1].entries()) {
      const m = s.marks[i], t = s.inputs[0]
      // A mark is centred on its value, or as near to that as it can be inside the track.
      const at = rtl ? t.right - share * t.width : t.left + share * t.width, half = (m.right - m.left) / 2
      near((m.left + m.right) / 2, Math.min(Math.max(at, t.left + half), t.right - half), `${name} ${id}: centre of ${m.text}`)
      assert.ok(m.left >= t.left - 0.5 && m.right <= t.right + 0.5, `${name} ${id}: ${m.text} leaves the track`)
    }
  }
  const wrapped = await measure(page, "wrapped")
  assert.ok(wrapped.marks[2].height > wrapped.line * 1.5, name + ": the long mark wraps")

  const tall = await measure(page, "tall")
  near(tall.wrap.height, tall.inputs[0].height, name + ": a vertical slider without marks is as tall as its track")
  const scale = await measure(page, "tall-marked")
  near(scale.wrap.height, scale.inputs[0].height + scale.line, name + ": vertical marks add half a line at each end")
  for (const [i, share] of [0, 0.25, 1].entries()) {
    const m = scale.marks[i], t = scale.inputs[0]
    near((m.top + m.bottom) / 2, t.bottom - share * t.height, `${name}: vertical mark ${m.text}`)
    assert.ok(m.top >= scale.head.bottom && m.bottom <= scale.field.bottom + 0.5, `${name}: ${m.text} leaves the slider`)
  }
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), name + ": the page scrolls sideways")
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const { width, theme = "light", dir = "ltr", touch = false } of [
    { width: 1280 }, { width: 1280, theme: "dark", dir: "rtl" }, { width: 320, touch: true }, { width: 320, theme: "dark", dir: "rtl", touch: true },
  ]) {
    const name = [width, theme, dir].join("-")
    const context = await browser.newContext({ viewport: { width, height: 900 }, hasTouch: touch, isMobile: touch })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("console", m => { if (m.type() === "error" || m.type() === "warning") errors.push(m.text()) })
    page.on("pageerror", e => errors.push(String(e)))
    await page.goto(`${origin}/#/?dir=${dir}&theme=${theme}`)
    await page.waitForFunction(() => window.__FW_WASM_READY__ === true, undefined, { timeout: 30000 })
    await page.locator(`main[dir=${dir}] #plain`).waitFor()
    await check(page, name, touch, dir === "rtl")

    // Labels that come and go take their room with them.
    const before = await measure(page, "live")
    near(before.wrap.height, (touch ? 44 : 16) + 4, name + ": empty marks keep no line")
    await page.locator("#toggle").click()
    await page.getByText("Middle", { exact: true }).waitFor()
    const during = await measure(page, "live")
    near(during.field.height, before.field.height + during.line, name + ": shown marks")
    await page.locator("#toggle").click()
    await page.getByText("Middle", { exact: true }).waitFor({ state: "detached" })
    near((await measure(page, "live")).field.height, before.field.height, name + ": marks gone")

    // The whole track answers the pointer, and the keyboard ring is not cut off.
    for (const id of ["plain", "marked", "tall-marked"]) {
      const input = page.locator("#" + id)
      await input.scrollIntoViewIfNeeded()
      const hit = await input.evaluate(e => {
        const r = e.getBoundingClientRect(), x = r.left + r.width / 2, y = r.top + r.height / 2
        return [[x, r.top + 1], [x, r.bottom - 1], [r.left + 1, y], [r.right - 1, y]].every(p => document.elementFromPoint(...p) === e)
      })
      assert.ok(hit, `${name}: something covers the edge of ${id}`)
      await input.press("ArrowRight")
      const ring = await input.evaluate(e => {
        const clipped = []
        for (let p = e.parentElement; p !== document.querySelector("main"); p = p.parentElement) {
          const s = getComputedStyle(p)
          if (s.overflowX !== "visible" || s.overflowY !== "visible" || s.contain.includes("paint")) clipped.push(p.outerHTML.slice(0, 80))
        }
        return { visible: e.matches(":focus-visible"), style: getComputedStyle(e).outlineStyle, clipped }
      })
      assert.ok(ring.visible && ring.style !== "none", `${name}: ${id} shows no focus ring`)
      assert.deepEqual(ring.clipped, [], `${name}: ${id}'s ring is cut off`)
    }
    if (process.env.SHOTS) {
      await page.locator("#marked").focus()
      await page.screenshot({ path: join(process.env.SHOTS, `sliderscale-${name}.png`), fullPage: true })
    }

    // A roomy spacing scale is about the space between things, not inside a slider.
    await page.evaluate(() => {
      for (const e of [document.documentElement, document.querySelector("main")]) for (const step of ["lg", "xl"]) e.style.setProperty("--fw-space-" + step, "8rem")
    })
    await check(page, name + " roomy", touch, dir === "rtl")
    await context.close()
  }
  assert.deepEqual(errors, [], "console errors or warnings")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
console.log("sliderscale ok")
