// Checks reported issues whose fixes depend on real layout, focus, links and storage.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-issues-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./issues"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Issues</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const picture = '<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="900"><rect width="1600" height="900" fill="teal"/></svg>'
const fetched = []
const server = createServer((req, res) => {
  if (req.url.endsWith(".svg")) fetched.push(req.url)
  const [type, body] = req.url.endsWith(".svg") ? ["image/svg+xml", picture] : files[req.url] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type })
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
  async function open(width, options = {}) {
    const context = await browser.newContext({ viewport: { width, height: 800 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    return page
  }
  const css = (page, selector, property) => page.locator(selector).evaluate((el, p) => getComputedStyle(el).getPropertyValue(p), property)
  const focused = page => page.evaluate(() => document.activeElement.id)

  const wide = await open(1280)
  await wide.waitForLoadState("networkidle")
  const firstLoad = [...fetched]
  const $ = selector => wide.locator(selector)
  await check("#156 document reset", async () => {
    assert.equal(await css(wide, "body", "margin-top"), "0px")
    assert.equal(await $("#root").evaluate(el => el.getBoundingClientRect().left), 0)
  })
  await check("#140 and #170 mode switch", async () => {
    assert.equal(await $("#loaded").innerText(), "loaded:")
    const light = await css(wide, "#root", "background-color")
    await $("#mode").click()
    await wide.locator('#root[data-theme="dark"]').waitFor()
    await wide.waitForFunction(before => getComputedStyle(document.querySelector("#root")).backgroundColor !== before, light)
    assert.equal(await $("#chosen").innerText(), "chosen:dark")
    await wide.reload()
    await wide.waitForFunction(() => window.__FW_WASM_READY__)
    assert.equal(await $("#loaded").innerText(), "loaded:dark")
    assert.equal(await $("#chosen").innerText(), "none")
    await $("#mode").click()
  })
  await check("#144 signal leaves the palette red", async () => {
    const value = name => wide.evaluate(n => getComputedStyle(document.documentElement).getPropertyValue(n).trim().toUpperCase(), name)
    assert.equal(await value("--fw-signal"), await value("--fw-fg"))
    assert.equal(await value("--fw-red"), "#D2291C")
  })
  await check("#149 skip link", async () => {
    await $("#skip").focus()
    assert.ok(await $("#skip").evaluate(el => el.getBoundingClientRect().top >= 0))
    assert.equal(await $("#skip").getAttribute("href"), "#main")
    const before = wide.url()
    await wide.keyboard.press("Enter")
    assert.equal(await focused(wide), "main")
    assert.equal(wide.url(), before)
  })
  await check("#148, #146, #151 and #143 NavBar", async () => {
    const brand = wide.getByRole("link", { name: "Earl Cameron", exact: true })
    assert.equal(await brand.count(), 1)
    assert.equal(await brand.evaluate(el => getComputedStyle(el).fontWeight), "400")
    assert.equal(await wide.getByRole("link", { name: /^Source.*\(opens in a new tab\)$/ }).getAttribute("hreflang"), "es")
    assert.ok(await $("#nav-ext").getByText("\u2197").isVisible())
    assert.ok(await $("#nav-wide").isVisible())
    assert.ok(!await $("#nav-narrow").isVisible())
  })
  await check("#145 underline mark", async () => {
    assert.equal(await $("#nav-home").getAttribute("aria-current"), "page")
    assert.equal(await css(wide, "#nav-home", "box-shadow"), "none")
    assert.match(await css(wide, "#nav-home", "text-decoration-line"), /underline/)
  })
  await check("#178 reactive link", async () => {
    for (const id of ["#follow", "#follow-link"]) {
      await $(id).evaluate(el => { el.dataset.kept = "yes" })
      await $(id).focus()
      await wide.evaluate(() => document.querySelector("#to-mail").click())
      assert.equal(await $(id).getAttribute("href"), "mailto:a@example.com?subject=hi")
      assert.equal(await focused(wide), id.slice(1))
      for (const empty of ["#to-none", "#to-script"]) {
        await wide.evaluate(s => document.querySelector(s).click(), empty)
        assert.ok(!await $(id).getAttribute("href"), id + " after " + empty + " has href " + await $(id).getAttribute("href"))
        assert.equal(await $(id).getAttribute("aria-disabled"), "true")
      }
      await $("#to-away").click()
      assert.equal(await $(id).getAttribute("aria-disabled") || "", "")
      assert.equal(await $(id).getAttribute("data-kept"), "yes")
      await $(id).click()
      await $("#away").waitFor()
      assert.equal(new URL(wide.url()).hash, "#/away")
      await wide.goBack()
      await $("#follow").waitFor()
    }
  })
  await check("#174 empty badge", async () => {
    const width = () => $("#badged").evaluate(el => el.getBoundingClientRect().width)
    const bare = await width()
    await $("#badge-on").click()
    assert.ok(await $("#badged").getByText("3").isVisible())
    assert.ok(await width() > bare)
    assert.ok(await $("#relabelled").evaluate(el => [el, ...el.querySelectorAll("*")].every(n => n.scrollWidth <= n.clientWidth + 1 || getComputedStyle(n).display === "inline")), "a longer label is cut off")
    assert.ok(await $("#relabelled").evaluate(el => {
      const range = document.createRange()
      range.selectNodeContents(el)
      const text = range.getBoundingClientRect(), own = el.getBoundingClientRect()
      return text.left >= own.left && text.right <= own.right
    }), "a longer label leaves the button")
    await $("#badge-off").click()
    assert.equal(await width(), bare)
  })
  await check("#171 affixes", async () => {
    for (const [field, text] of [["#secret", "Show"], ["#slug", "/blog/"]]) {
      const label = wide.getByText(text, { exact: true })
      const lines = await label.evaluate(el => {
        const range = document.createRange()
        range.selectNodeContents(el)
        return new Set([...range.getClientRects()].map(r => Math.round(r.top))).size
      })
      assert.equal(lines, 1, field)
    }
  })
  await check("#169 description", async () => {
    const id = await $("#project").getAttribute("aria-describedby")
    assert.equal(await wide.locator("#" + id).innerText(), "4,149 commits")
    assert.equal(await wide.getByRole("link", { name: "CashFlux", exact: true }).count(), 1)
  })
  await check("#150 quiet disclosure", async () => {
    assert.equal(await css(wide, "#quiet", "border-left-width"), "0px")
    assert.notEqual(await css(wide, "#quiet", "border-top-width"), "0px")
    await $("#quiet summary").press("Enter")
    await $("#quiet").getByText("Body").waitFor()
  })
  await check("#155 row at desktop width", async () => {
    const tops = await $("#actions button").evaluateAll(els => els.map(el => el.getBoundingClientRect().top))
    assert.equal(tops[0], tops[1])
  })
  await check("#175 code lines", async () => {
    const rows = await $("#source [data-line]").evaluateAll(els => els.map(el => el.getBoundingClientRect().toJSON()))
    assert.equal(rows.length, 4)
    for (const [i, row] of rows.entries()) {
      assert.ok(Math.abs(row.height - rows[0].height) < 1, "line " + i + " is " + row.height + " tall, not " + rows[0].height)
      if (i) assert.ok(Math.abs(row.top - rows[i - 1].bottom) < 1, "line " + i + " leaves a gap of " + (row.top - rows[i - 1].bottom))
    }
    assert.notEqual(await css(wide, '#source [data-token="keyword"]', "color"), await css(wide, "#source", "color"))
    assert.notEqual(await css(wide, '#source [data-line][data-highlight="true"]', "border-left-color"), "rgba(0, 0, 0, 0)")
    const selected = await $("#source code").evaluate(el => {
      getSelection().selectAllChildren(el)
      const text = getSelection().toString()
      getSelection().removeAllRanges()
      return text
    })
    assert.match(selected, /func main\(\) \{\n\n.*\/\/ marked\n\}/s)
  })
  await check("#153 themed, lazy and cropped pictures", async () => {
    assert.ok(firstLoad.includes("/hero-light.svg"))
    assert.ok(!firstLoad.includes("/hero-dark.svg"), "the hidden dark picture was downloaded")
    assert.ok(!firstLoad.some(url => url.startsWith("/crop")), "a picture far below the fold was downloaded")
    assert.equal(await $("#hero").getAttribute("fetchpriority"), "high")
    const hero = await $("#hero").boundingBox()
    assert.ok(hero.width <= 1280 && Math.abs(hero.width / hero.height - 16 / 9) < 0.02, "hero is " + hero.width + " by " + hero.height)
    await $("#mode").click()
    await wide.waitForFunction(() => document.querySelector("#hero-dark").naturalWidth > 0)
    assert.ok(await $("#hero-dark").isVisible() && !await $("#hero").isVisible())
    assert.ok(fetched.includes("/hero-dark.svg"))
    await $("#mode").click()
    await $("#crop").scrollIntoViewIfNeeded()
    await wide.waitForFunction(() => document.querySelector("#crop").naturalWidth > 0)
    const crop = await $("#crop").boundingBox()
    assert.ok(Math.abs(crop.width - crop.height) < 1, "crop is " + crop.width + " by " + crop.height)
    assert.ok(fetched.includes("/crop-wide.svg") && !fetched.includes("/crop-narrow.svg"))
  })
  await check("#152 language switch", async () => {
    const link = name => $("#lang-links").getByRole("link", { name, exact: true })
    assert.equal(await link("English").getAttribute("aria-current"), "true")
    assert.equal(await link("Español").getAttribute("hreflang"), "es")
    assert.equal(await link("العربية").getAttribute("dir"), "rtl")
    assert.equal(await link("العربية").getAttribute("href"), "https://ar.example.com/page")
    await $("#lang-place").getByRole("button", { name: "Español (ES)" }).click()
    await wide.waitForFunction(() => document.documentElement.lang === "es")
    assert.equal(await link("Español").getAttribute("aria-current"), "true")
    await $("#lang-place").getByRole("button", { name: "English (EN)" }).click()
    await wide.waitForFunction(() => document.documentElement.lang === "en")
    await wide.route("https://ar.example.com/**", route => route.fulfill({ contentType: "text/html", body: "<title>ar</title>" }))
    await $("#lang-select").selectOption("ar")
    await wide.waitForURL("https://ar.example.com/page")
  })

  const phone = await open(390)
  await check("#153 a phone gets the narrow picture", async () => {
    await phone.locator("#crop").scrollIntoViewIfNeeded()
    await phone.waitForFunction(() => document.querySelector("#crop").naturalWidth > 0)
    assert.ok(fetched.includes("/crop-narrow.svg"))
    assert.ok((await phone.locator("#hero").boundingBox()).width <= 390)
    await phone.evaluate(() => scrollTo(0, 0))
  })
  const p = selector => phone.locator(selector)
  await check("#155 full-width actions on a phone", async () => {
    const [box, ...rows] = [await p("#actions").boundingBox(), ...await p("#actions button").evaluateAll(els => els.map(el => el.getBoundingClientRect().toJSON()))]
    assert.ok(rows[1].top >= rows[0].bottom)
    for (const row of rows) assert.ok(Math.abs(row.width - box.width) < 1, "button is " + row.width + " of " + box.width)
    const offset = await p("#actions button").first().evaluate(el => {
      const range = document.createRange()
      range.selectNodeContents(el)
      const text = range.getBoundingClientRect(), own = el.getBoundingClientRect()
      return Math.abs((text.left + text.right) / 2 - (own.left + own.right) / 2)
    })
    assert.ok(offset < 1.5, "label is off centre by " + offset)
  })
  await check("#143 narrow brand size", async () => {
    assert.equal(await phone.getByRole("link", { name: "Earl Cameron" }).evaluate(el => getComputedStyle(el).fontSize), "15px")
  })
  await check("#166 Escape closes the menu", async () => {
    const menu = p("#bar-menu")
    for (const inside of [false, true]) {
      await menu.focus()
      await phone.keyboard.press("Enter")
      assert.equal(await menu.getAttribute("aria-expanded"), "true")
      assert.ok(await p("#nav-narrow").isVisible())
      assert.ok(!await p("#nav-wide").isVisible())
      if (inside) await p("#nav-home").focus()
      await phone.keyboard.press("Escape")
      assert.equal(await menu.getAttribute("aria-expanded"), "false")
      assert.equal(await focused(phone), "bar-menu")
    }
  })
  assert.deepEqual(errors, [], "browser errors")
  console.log("Reported issues passed")
} finally {
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
