// Checks where the focus goes when the save of a Form fails in Chromium, on the page and in a
// drawer: to the first refused field, or back to where it was with the message on screen, and
// nowhere when the person has moved it on while the save ran.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-formfocus-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./formfocus"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const [app, exec] = await Promise.all([readFile(wasm), readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))])
const page0 = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Form focus</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const files = { "/app.wasm": ["application/wasm", app], "/exec.js": ["text/javascript", exec] }
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", page0]
  res.writeHead(200, { "Content-Type": type, "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'" })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const origin = "http://127.0.0.1:" + server.address().port
  for (const [width, height, theme] of [[1280, 800, "light"], [375, 640, "dark"]]) {
    for (const id of ["f", "d"]) {
      const context = await browser.newContext({ viewport: { width, height }, reducedMotion: "reduce" })
      const page = await context.newPage()
      page.setDefaultTimeout(8000)
      page.on("pageerror", e => errors.push(e.message))
      page.on("console", msg => {
        if (msg.type() === "error" || /panic:|fatal error:|unhandled error|gowebframewidgets:/.test(msg.text())) errors.push(msg.text())
      })
      const check = async (name, run) => {
        try {
          await page.goto("about:blank")
          await page.goto(origin + "/")
          await page.waitForFunction(() => window.__FW_WASM_READY__)
          await page.evaluate(theme => { document.documentElement.dataset.theme = theme }, theme)
          if (id === "d") await page.getByRole("button", { name: "Open the drawer" }).click()
          await run()
        } catch (e) {
          throw new Error([`${name} (${id}, ${width} px)`, ...errors].join("\n"), { cause: e })
        }
      }
      const submit = page.locator(`#${id} button[type="submit"]`)
      const field = name => page.locator(`#${id}-${name}`)
      const alert = page.locator(`#${id} [role="alert"]`)
      const isFocused = locator => locator.evaluate(el => document.activeElement === el)
      const focused = () => page.evaluate(() => {
        const el = document.activeElement
        return el === document.body ? "body" : el.id || el.textContent.trim()
      })
      const press = name => page.locator(`#${id}-${name}`).evaluate(el => el.click())
      const busy = () => page.locator(`#${id} button[type="submit"][aria-busy="true"]`).waitFor()
      // The browser drops the focus from a disabled control as it draws the next frame.
      const dropped = () => page.waitForFunction(() => document.activeElement === document.body)
      const settled = async () => {
        await page.locator(`#${id} button[type="submit"][aria-busy="false"]`).waitFor()
        await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))))
      }
      // answer ends the save and waits until the form is drawn again.
      const answer = async name => {
        await press("answer-" + name)
        await settled()
      }
      // onScreen checks that nothing covers the corners of the element and that it is in the window.
      const onScreen = async (locator, what) => {
        const hidden = await locator.evaluate(el => {
          const r = el.getBoundingClientRect()
          return [[r.left + 3, r.top + 3], [r.right - 3, r.top + 3], [r.left + 3, r.bottom - 3], [r.right - 3, r.bottom - 3]]
            .filter(([x, y]) => {
              const hit = document.elementFromPoint(x, y)
              return !hit || !el.contains(hit)
            }).map(p => p.map(Math.round).join())
        })
        assert.deepEqual(hidden, [], what + " is on screen and uncovered")
      }

      await check("refused fields: the first one takes the focus", async () => {
        await submit.click()
        await busy()
        await dropped()
        await answer("n2-n9")
        assert.equal(await focused(), id + "-n2")
        assert.equal(await field("n2").getAttribute("aria-invalid"), "true")
        await onScreen(field("n2"), "the refused field")
        await onScreen(page.locator(`#${id} [data-span]`, { has: field("n2") }), "the refused field with its label and message")
        assert.match(await page.locator(`#${id}`).innerText(), /The server refused n2/)
        if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `formfocus-refused-${id}-${width}.png`) })
      })

      await check("the save ends before the page is drawn again: the refused field still takes the focus", async () => {
        await submit.click()
        await busy()
        await dropped()
        await answer("in-batch")
        assert.equal(await focused(), id + "-n2")
      })

      await check("a refused radio group: its first option takes the focus", async () => {
        await submit.click()
        await busy()
        await dropped()
        await answer("pick")
        assert.ok(await isFocused(page.locator(`#${id}-pick input`).first()), "focus is on " + await focused())
      })

      await check("a refused field in a closed fold: the fold opens first", async () => {
        await submit.click()
        await busy()
        await dropped()
        await answer("folded")
        assert.equal(await focused(), id + "-folded")
        await onScreen(field("folded"), "the refused field")
      })

      await check("no refused fields: the button has the focus again and the message shows", async () => {
        for (let i = 0; i < 2; i++) {
          await submit.click()
          await busy()
          await dropped()
          assert.equal(await alert.count(), 0)
          await answer("none")
          assert.ok(await isFocused(submit), "focus is on " + await focused())
          assert.match(await alert.innerText(), /not available/)
          await onScreen(alert, "the message")
          if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `formfocus-message-${id}-${width}.png`) })
        }
      })

      await check("Enter in a field: that field has the focus again", async () => {
        await field("n4").press("Enter")
        await busy()
        await dropped()
        await answer("none")
        assert.equal(await focused(), id + "-n4")
        await onScreen(alert, "the message")
      })

      await check("a save that fails at once", async () => {
        await submit.evaluate((el, answer) => {
          el.focus()
          el.click()
          document.getElementById(answer).click()
        }, id + "-answer-n2-n9")
        await page.waitForFunction(name => document.activeElement.id === name, id + "-n2")
      })

      await check("the record changed while the save ran: the button has the focus again", async () => {
        await submit.click()
        await busy()
        await dropped()
        await press("touch")
        await answer("none")
        assert.ok(await isFocused(submit), "focus is on " + await focused())
      })

      for (const result of ["none", "n2-n9", "folded"]) {
        await check("focus moved while the save ran: it stays there, on screen: " + result, async () => {
          await submit.click()
          await busy()
          const other = id === "f" ? page.locator("#outside") : page.locator("#d").getByRole("button", { name: "Cancel" })
          await other.focus()
          const errorsShown = page.locator(`#${id} [aria-invalid="true"], #${id} [role="alert"]`)
          await answer(result)
          assert.ok(await isFocused(other), "focus is on " + await focused())
          assert.ok(await errorsShown.count() > 0, "the error is in the page")
          // A fold that opens above the control may push it out, but nothing scrolls away from it.
          const top = await other.evaluate(el => Math.round(el.getBoundingClientRect().top))
          if (result !== "folded") assert.ok(top >= 0 && top < height, "the focused control is on screen, at " + top)
        })
      }
      await context.close()
    }
  }
  assert.deepEqual(errors, [], "console errors, warnings or page errors")
  console.log("formfocus: ok")
} finally {
  await browser.close()
  server.close()
  await rm(dir, { recursive: true, force: true })
}
