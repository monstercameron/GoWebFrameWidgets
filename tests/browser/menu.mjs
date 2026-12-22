// Checks in Chromium that the labels of one menu panel start at the same place, in Menu,
// Menubar, SplitButton and ContextMenu: with no icons an entry with a submenu is not
// indented, with an icon or a check every entry keeps the same column, and each nested
// panel is judged by its own entries. In both text directions, on a phone and a desktop.
// MENU_SHOTS=<dir> also saves screenshots in every colour mode.
import assert from "node:assert/strict"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { execFileSync } from "node:child_process"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-menu-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./menu"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axe] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Menus</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

// Whether the panels of a variant keep the leading column, outermost first.
const variants = {
  plain: [false, false, false],
  icon: [true, false, false],
  parenticon: [true, false, false],
  check: [true, false, false],
  innericon: [false, true, false],
}

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  async function open(width, path) {
    const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce" })
    await context.route(/.*/, r => r.request().url().startsWith(origin) ? r.continue() : r.abort())
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + path)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("#plain-menu").waitFor()
    return { context, page }
  }
  const panels = page => page.locator('ul[role="menu"]:visible')
  // Opens a menu and its submenus down to depth panels.
  async function show(page, trigger, depth) {
    await page.locator("#" + trigger).click({ button: trigger.endsWith("-context") ? "right" : "left" })
    await panels(page).first().waitFor()
    for (let i = 1; i < depth; i++) {
      await panels(page).nth(i - 1).locator(':scope > li > [aria-haspopup="menu"]').click()
      await panels(page).nth(i).waitFor()
    }
  }
  async function hide(page) {
    for (let i = await panels(page).count(); i > 0; i--) {
      await page.keyboard.press("Escape")
      await panels(page).nth(i - 1).waitFor({ state: "detached" })
    }
  }
  // How far each label's text starts from the inner edge of its row, per panel,
  // measured from the side the text starts on.
  const insets = page => panels(page).evaluateAll(uls => uls.map(ul => [...ul.children].flatMap(li => {
    const row = li.matches('[role^="menuitem"]') ? li : li.querySelector(':scope > [role="menuitem"]')
    if (!row) return []
    const range = document.createRange()
    range.selectNodeContents([...row.children].find(el => el.getAttribute("aria-hidden") !== "true"))
    const text = range.getBoundingClientRect(), box = ul.getBoundingClientRect(), style = getComputedStyle(row)
    const start = style.direction === "rtl" ? box.right - text.right : text.left - box.left
    const panel = getComputedStyle(ul)
    return [start - parseFloat(style.paddingInlineStart) - parseFloat(panel.paddingInlineStart) - parseFloat(panel.borderInlineStartWidth)]
  })))

  for (const path of ["/", "/ar"]) {
    for (const width of [375, 1280]) {
      const { context, page } = await open(width, path)
      assert.equal(await page.evaluate(() => getComputedStyle(document.querySelector("main")).direction), path === "/ar" ? "rtl" : "ltr")
      for (const [variant, leads] of Object.entries(variants)) {
        for (const kind of ["menu", "menubar", "split-menu", "context"]) {
          await check(`${path} at ${width}: the labels of ${variant}-${kind} line up`, async () => {
            await show(page, `${variant}-${kind}`, leads.length)
            const got = await insets(page)
            assert.deepEqual(got.map(p => p.length), [3, 2, 2], "rows per panel")
            got.forEach((starts, i) => {
              assert.ok(Math.max(...starts) - Math.min(...starts) < 0.5, `panel ${i}: labels start at ${starts}`)
              if (leads[i]) assert.ok(starts[0] > 10, `panel ${i}: no room for the icon, labels start at ${starts}`)
              else assert.ok(Math.abs(starts[0]) < 0.5, `panel ${i}: labels are indented by ${starts}`)
            })
            await hide(page)
          })
        }
      }
      await check(`${path} at ${width}: axe finds no violations in the open menus`, async () => {
        await page.addScriptTag({ content: axe })
        await show(page, "innericon-menu", 3)
        const found = await page.evaluate(async () => {
          const result = await window.axe.run(document.querySelector('ul[role="menu"]'), { runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] } })
          return result.violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" | "))
        })
        assert.deepEqual(found, [])
        await hide(page)
      })
      await context.close()
    }
  }

  if (process.env.MENU_SHOTS) {
    for (const [name, path] of [["light", "/"], ["dark", "/dark"], ["contrast", "/contrast"], ["ar", "/ar"]]) {
      for (const width of [375, 1280]) {
        for (const variant of ["plain", "icon"]) {
          const { context, page } = await open(width, path)
          await show(page, variant + "-menu", 2)
          await page.screenshot({ path: join(process.env.MENU_SHOTS, `${name}-${width}-${variant}.png`), clip: { x: name === "ar" ? Math.max(width - 700, 0) : 0, y: 0, width: Math.min(width, 700), height: 500 } })
          await context.close()
        }
      }
    }
  }

  assert.deepEqual(errors, [], "browser errors")
  console.log("Menu checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}

async function check(name, run) {
  try {
    await run()
  } catch (e) {
    throw new Error(name + "\n" + [...errors].join("\n"), { cause: e })
  }
}
