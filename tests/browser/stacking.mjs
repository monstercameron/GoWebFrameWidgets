// Checks the order of open surfaces in Chromium: the dialog, drawer, command palette or
// viewer that opened last is on top, whatever was mounted first. Each check asks the page
// what is painted at a point and presses it with the mouse, then looks at the focus,
// Escape, the inert surfaces below, and the popups and toasts used in the top surface.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { createRequire } from "node:module"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-stacking-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./stacking"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec, axeSource] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js")), readFile(createRequire(import.meta.url).resolve("axe-core/axe.min.js"), "utf8")])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Stacking</title><div id="theme" data-theme="light"><div id="app"></div><div id="modal-root"></div></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec],
  "/dial.svg": ["image/svg+xml", '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="30" fill="gray"/></svg>'] }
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

  async function open(route = "/", options = {}) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...options })
    const page = await context.newPage()
    page.setDefaultTimeout(8000)
    page.on("pageerror", e => errors.push(e.message))
    page.on("console", msg => {
      if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
    })
    await page.goto(origin + "/#" + route)
    await page.waitForFunction(() => window.__FW_WASM_READY__)
    await page.locator("main h1").waitFor({ state: "attached" })
    await page.addScriptTag({ content: axeSource })
    // elementFromPoint looks through inert elements, so a surface that is covered by an
    // inert one would seem to be on top. painted takes the marks away while it looks.
    await page.evaluate(() => {
      window.painted = (x, y) => {
        const marked = [...document.querySelectorAll("[inert]")]
        marked.forEach(el => { el.inert = false })
        const hit = document.elementFromPoint(x, y)
        marked.forEach(el => { el.inert = true })
        return hit
      }
    })
    const rest = () => page.waitForFunction(() => document.getAnimations().every(a => a.playState !== "running"))
    const at = {
      context, page, rest,
      drawer: page.getByRole("dialog", { name: "Edit gauge", includeHidden: true }),
      ask: page.getByRole("alertdialog", { includeHidden: true }),
      early: page.getByRole("dialog", { name: "Mounted first", includeHidden: true }),
      focused: () => page.evaluate(() => document.activeElement.id || document.activeElement.textContent),
      log: async () => (await page.locator("#log").textContent()).trim(),
      gone: async surface => { await surface.waitFor({ state: "detached" }); await rest() },
      // Presses where the element is drawn, without Playwright's own look at what covers it.
      press: async target => {
        const b = await target.boundingBox()
        await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2)
      },
      // A surface is on top when nothing else is hit anywhere in it, and it can be used.
      onTop: async surface => {
        await surface.waitFor()
        await rest()
        const over = await surface.evaluate(el => {
          const r = el.getBoundingClientRect(), hits = []
          for (const fx of [0.05, 0.35, 0.65, 0.95]) for (const fy of [0.05, 0.35, 0.65, 0.95]) {
            const hit = window.painted(r.left + r.width * fx, r.top + r.height * fy)
            if (!el.contains(hit)) hits.push(hit && (hit.closest("[role]") || hit).outerHTML.slice(0, 120))
          }
          return { hits, inert: !!el.closest("[inert]"), hidden: !!el.closest('[aria-hidden="true"]'), focus: el.contains(document.activeElement) }
        })
        assert.deepEqual(over, { hits: [], inert: false, hidden: false, focus: true })
      },
      below: async surface => assert.ok(await surface.evaluate(el => !!el.closest("[inert]")), "the surface below is inert"),
      // Tab and Shift+Tab stay in the surface.
      trapped: async surface => {
        for (const key of ["Tab", "Shift+Tab"]) for (let i = 0; i < 9; i++) {
          await page.keyboard.press(key)
          assert.ok(await surface.evaluate(el => el.contains(document.activeElement)), key + " left the surface for " + await at.focused())
        }
      },
      axe: async () => {
        const found = await page.evaluate(async () => (await axe.run(document, { runOnly: ["wcag2a", "wcag2aa", "wcag21aa", "best-practice"] })).violations.map(v => v.id + ": " + v.nodes.map(n => n.html).join(" ")))
        assert.deepEqual(found, [], "axe violations")
      },
      shoot: async name => {
        if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, name + ".png") })
      },
    }
    return at
  }

  // A drawer that is open when it is mounted puts the dialog in its body before itself.
  for (const route of ["/", "/open"]) {
    const { context, page, drawer, ask, focused, gone, press, onTop, below, trapped, axe, shoot } = await open(route)
    const name = "a dialog in the body of a drawer at " + route + ": "
    if (route === "/") await page.locator("#edit").click()
    await check(name + "opens on top", async () => {
      await onTop(drawer)
      await press(page.locator("#remove"))
      await onTop(ask)
      await below(drawer)
      await trapped(ask)
      await axe()
      await shoot("stacking-light" + route.replace("/", "-"))
    })
    await check(name + "a real press reaches it, and the focus returns to the drawer", async () => {
      await press(ask.getByRole("button", { name: "Keep" }))
      await gone(ask)
      await onTop(drawer)
      assert.equal(await focused(), "remove")
    })
    await check(name + "Escape closes the top one first", async () => {
      await press(page.locator("#remove"))
      await onTop(ask)
      await page.keyboard.press("Escape")
      await gone(ask)
      await onTop(drawer)
      assert.equal(await focused(), "remove")
      await page.keyboard.press("Escape")
      await gone(drawer)
      if (route === "/") assert.equal(await focused(), "edit")
    })
    await check(name + "reopening both keeps the order", async () => {
      await press(page.locator("#edit"))
      await onTop(drawer)
      for (let i = 0; i < 2; i++) {
        await press(page.locator("#remove"))
        await onTop(ask)
        await press(ask.getByRole("button", { name: "Keep" }))
        await gone(ask)
      }
      await onTop(drawer)
    })
    await context.close()
  }

  await check("a drawer and its dialog that are both open from the start", async () => {
    const { context, page, drawer, ask, gone, onTop, below, trapped } = await open("/both")
    await onTop(ask)
    await below(drawer)
    await trapped(ask)
    await page.keyboard.press("Escape")
    await gone(ask)
    await onTop(drawer)
    await trapped(drawer)
    await context.close()
  })

  await check("popups and toasts used in the top dialog are above it", async () => {
    const { context, page, ask, log, press, onTop, rest, shoot } = await open("/open")
    await press(page.locator("#remove"))
    await onTop(ask)
    await page.locator("#size").focus()
    await page.keyboard.type("la")
    await page.getByRole("option", { name: "Large" }).waitFor()
    await shoot("stacking-select")
    await press(page.getByRole("option", { name: "Large" }))
    await press(page.locator("#unit"))
    await page.getByRole("menuitem", { name: "Inches" }).waitFor()
    await rest()
    await shoot("stacking-menu")
    await press(page.getByRole("menuitem", { name: "Inches" }))
    assert.equal(await page.locator("#picked").textContent(), "l/in")
    // Escape closes the popup, not the dialog around it.
    await press(page.locator("#unit"))
    await page.locator('[role="menu"]').waitFor()
    await page.keyboard.press("Escape")
    await page.locator('[role="menu"]').waitFor({ state: "hidden" })
    assert.equal(await ask.count(), 1)
    await press(page.locator("#toast"))
    const undo = page.getByRole("button", { name: "Undo copy", includeHidden: true })
    await undo.waitFor()
    await rest()
    await shoot("stacking-toast")
    const hit = await undo.evaluate(el => {
      const r = el.getBoundingClientRect()
      return { over: el.contains(window.painted(r.left + r.width / 2, r.top + r.height / 2)), inert: !!el.closest("[inert]") }
    })
    assert.deepEqual(hit, { over: true, inert: false }, "the toast's button can be pressed")
    await press(undo)
    assert.equal(await log(), "undo")
    await context.close()
  })

  await check("a dialog mounted before the drawer opens over it, and the drawer over the dialog", async () => {
    const { context, page, drawer, early, focused, gone, press, onTop, below } = await open()
    await press(page.locator("#edit"))
    await onTop(drawer)
    await press(page.locator("#drawer-first"))
    await onTop(early)
    await below(drawer)
    await press(page.locator("#early-press"))
    assert.equal(await page.locator("#presses").textContent(), "1")
    // Its backdrop covers the drawer too: a press there closes the dialog, not the drawer.
    await page.mouse.click(1270, 790)
    await gone(early)
    await onTop(drawer)
    assert.equal(await focused(), "drawer-first")
    await page.keyboard.press("Escape")
    await gone(drawer)
    await press(page.locator("#first"))
    await onTop(early)
    await press(page.locator("#early-edit"))
    await onTop(drawer)
    await below(early)
    await page.keyboard.press("Escape")
    await gone(drawer)
    await onTop(early)
    assert.equal(await focused(), "early-edit")
    await context.close()
  })

  await check("three deep, and one dialog that closes as the next opens", async () => {
    const { context, page, drawer, ask, early, gone, press, onTop } = await open("/open")
    await press(page.locator("#remove"))
    await onTop(ask)
    await press(page.locator("#ask-first"))
    await onTop(early)
    await page.keyboard.press("Escape")
    await gone(early)
    await onTop(ask)
    await press(ask.getByRole("button", { name: "Swap" }))
    await gone(ask)
    await onTop(early)
    await page.keyboard.press("Escape")
    await gone(early)
    // What opened it went with the other dialog, so the next Tab goes to the drawer.
    await page.keyboard.press("Tab")
    await onTop(drawer)
    await context.close()
  })

  await check("a command palette and a viewer open over the drawer, and page toasts stay above", async () => {
    const { context, page, drawer, log, gone, press, onTop, rest } = await open()
    await press(page.locator("#edit"))
    await onTop(drawer)
    await press(page.locator("#drawer-palette"))
    const palette = page.getByRole("dialog", { name: "Commands", includeHidden: true })
    await onTop(palette)
    await press(page.getByRole("option", { name: "Set zero" }))
    await gone(palette)
    assert.equal(await log(), "zero")
    await press(page.locator("#drawer-viewer"))
    const viewer = page.locator('[role="dialog"]').filter({ has: page.locator("figure") })
    await onTop(viewer)
    await page.keyboard.press("Escape")
    await gone(viewer)
    await onTop(drawer)
    await press(page.locator("#drawer-toast"))
    const toast = page.locator("#page-toasts strong")
    await toast.waitFor()
    await rest()
    assert.ok(await toast.evaluate(el => {
      const r = el.getBoundingClientRect()
      return el.contains(window.painted(r.left + r.width / 2, r.top + r.height / 2))
    }), "a toast of the page is drawn above the drawer")
    await context.close()
  })

  await check("dark and narrow, and right to left", async () => {
    const small = await open("/open", { viewport: { width: 390, height: 800 } })
    await small.page.evaluate(() => { document.querySelector("#theme").dataset.theme = "dark" })
    await small.press(small.page.locator("#remove"))
    await small.onTop(small.ask)
    await small.axe()
    await small.shoot("stacking-dark-narrow")
    await small.context.close()
    const ar = await open()
    await ar.page.locator("#ar").click()
    await ar.page.waitForFunction(() => document.documentElement.dir === "rtl")
    await ar.press(ar.page.locator("#edit"))
    await ar.onTop(ar.drawer)
    await ar.press(ar.page.locator("#drawer-first"))
    await ar.onTop(ar.early)
    await ar.shoot("stacking-ar")
    await ar.context.close()
  })

  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("stacking: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
