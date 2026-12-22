import { chartMotion, interactionMotion, widgetMotion } from "./motion.mjs"
import { reviewQueue } from "./review.mjs"
import { importReview, touchImport } from "./import.mjs"
import { dates } from "./dates.mjs"
import { inlineControls, suggestionControls } from "./inline.mjs"
import { nodes } from "./nodes.mjs"
import { board } from "./board.mjs"
import { editors } from "./editors.mjs"
import assert from "node:assert/strict"
import { spawn } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:net"
import { mkdtemp, rm, rmdir, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { createRequire } from "node:module"
import { setTimeout as delay } from "node:timers/promises"
import { chromium } from "playwright"

const require = createRequire(import.meta.url)
// Concurrent runs must never accept another build's readiness response.
async function localURL() {
  const probe = createServer()
  probe.listen(0, "127.0.0.1")
  await once(probe, "listening")
  const { port } = probe.address()
  const closed = once(probe, "close")
  probe.close()
  await closed
  return `http://127.0.0.1:${port}`
}
const baseURL = process.env.WIDGET_URL || await localURL()
const routes = ["/widgets", "/controls", "/charts", "/layouts", "/"]
const errors = []
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const server = process.env.WIDGET_URL ? null : spawn(process.env.WIDGET_SERVER || "./server", [], {
  env: { ...process.env, ADDR: new URL(baseURL).host },
  windowsHide: true, stdio: "inherit",
})

async function ready() {
  if (!server) return
  for (let i = 0; i < 100; i++) {
    assert.equal(server.exitCode, null, "Showcase server exited before startup")
    const response = await fetch(new URL("/readyz", baseURL)).catch(() => null)
    if (response?.ok) return
    await delay(100)
  }
  assert.fail("Showcase server failed readiness check")
}

async function open(page, path) {
  const response = await page.goto(path)
  assert.equal(response.status(), 200, path)
  await page.waitForFunction(() => window.__FW_WASM_READY__ === true, undefined, { timeout: 30000 })
  assert.equal(await page.locator("main").count(), 1, path)
  assert.equal(await page.locator("h1").count(), 1, path)
  const repeated = await page.evaluate(() => {
    const ids = new Set()
    const duplicates = []
    for (const { id } of document.querySelectorAll("[id]")) {
      if (ids.has(id)) duplicates.push(id)
      ids.add(id)
    }
    return duplicates
  })
  assert.deepEqual(repeated, [], path + " duplicate IDs")
}

// Synthetic drop listeners cannot exercise the native file input default action.
async function dropFile(page, input, rejectBatch = false) {
  const dir = await mkdtemp(join(tmpdir(), "widget-drop-"))
  const fixture = join(dir, "measurement.csv")
  const valid = join(dir, "empty.csv")
  try {
    await writeFile(fixture, "a,b")
    if (rejectBatch) await writeFile(valid, "")
    await input.scrollIntoViewIfNeeded()
    const box = await input.boundingBox()
    const x = box.x + box.width / 2
    const y = box.y + box.height / 2
    const session = await page.context().newCDPSession(page)
    try {
      for (const type of ["dragEnter", "dragOver", "drop"]) {
        await session.send("Input.dispatchDragEvent", {
          type, x, y, data: { items: [], files: rejectBatch ? [valid, fixture] : [fixture], dragOperationsMask: 1 },
        })
      }
    } finally {
      await session.detach()
    }
    if (rejectBatch) {
      await page.locator("#demo-filedrop [role=alert]").waitFor()
      return
    }
    await page.locator("#demo-filedrop-sum").getByText("measurement.csv", { exact: true }).waitFor()
    await input.setInputFiles([])
  } finally {
    await rm(fixture, { force: true })
    await rm(valid, { force: true })
    await rmdir(dir)
  }
}

async function fileSelection(page, inputID, lab, name) {
  const input = page.locator("#" + inputID)
  const log = page.locator("#clear-" + lab).locator("xpath=../..").locator("pre")
  assert.equal(await input.getAttribute("name"), name)
  if (lab === "filedrop") {
    await dropFile(page, input)
    assert.match(await log.innerText(), /OnFiles\("measurement.csv" 3 B/)
  }
  const file = { name: "Δ.csv", mimeType: "text/csv", buffer: Buffer.from("a,b") }
  await input.setInputFiles([file, { ...file, buffer: Buffer.alloc(0) }])
  const entries = await log.innerText()
  assert.match(entries, /OnFiles\("Δ.csv" 3 B text\/csv, "Δ.csv" 0 B text\/csv\)/)
  assert.match(entries, /OnChange\(2\)/)
  await input.setInputFiles([file])
  if (lab === "filedrop") {
    assert.equal(await page.locator("#demo-filedrop-sum").innerText(), "Δ.csv")
  }
  await input.setInputFiles([])
  assert.match(await log.innerText(), /OnFiles\(\)[\s\S]*OnChange\(0\)/)
  const disabled = page.locator("#param-" + lab + "-disabled")
  await disabled.click()
  assert.ok(await input.isDisabled())
  const before = await log.innerText()
  await input.dispatchEvent("change")
  assert.equal(await log.innerText(), before)
  await disabled.click()
  assert.ok(await input.isEnabled())
}

async function fileFieldRejection(page) {
  const $ = selector => page.locator(selector)
  const input = $("#lab-file")
  const error = $("#lab-file-err")
  if (!await input.evaluate(el => el.required)) await $("#param-file-required").click()
  await $("#param-file-maxFileBytes").fill("2")
  const files = () => input.evaluate(el => {
    const form = document.createElement("form")
    form.id = "attachment-test"
    document.body.append(form)
    el.setAttribute("form", form.id)
    try {
      return new FormData(form).getAll("attachments").map(f => [f.name, f.size])
    } finally {
      el.removeAttribute("form")
      form.remove()
    }
  })
  const valid = {name: "one.csv", mimeType: "text/csv", buffer: Buffer.from("1")}
  await input.setInputFiles([valid, {...valid, name:"two.csv", buffer: Buffer.from("123")}])
  assert.match(await error.innerText(), /File 2.*two\.csv.*size limit/)
  assert.equal(await input.getAttribute("aria-invalid"), "true")
  assert.ok((await input.getAttribute("aria-describedby")).split(" ").includes("lab-file-err"))
  assert.ok(await input.evaluate(el => el.validity.valueMissing && el === document.activeElement))
  assert.deepEqual(await files(), [["", 0]])
  await input.setInputFiles(valid)
  assert.equal(await error.innerText(), "")
  assert.deepEqual(await files(), [["one.csv", 1]])
  await input.dispatchEvent("cancel")
  assert.deepEqual(await files(), [["one.csv", 1]])
  await input.locator("xpath=../..").getByRole("button", {name:"Clear", exact:true}).press("Enter")
  assert.ok(await input.evaluate(el => el.validity.valueMissing && el === document.activeElement))
  await input.setInputFiles(valid)
  assert.deepEqual(await files(), [["one.csv", 1]])
  await $("#param-file-validateFile").click()
  await input.setInputFiles({...valid, name:"wrong.txt"})
  assert.match(await error.innerText(), /wrong\.txt.*CSV/i)
  await input.setInputFiles({...valid, name:"ONE.CSV"})
  assert.equal(await input.getAttribute("aria-invalid"), "false")
  assert.deepEqual(await files(), [["ONE.CSV", 1]])
}

async function fileRejection(page) {
  const input = page.locator("#demo-filedrop-input")
  const alert = page.locator("#demo-filedrop [role=alert]")
  await page.locator("#param-filedrop-required").click()
  await page.locator("#param-filedrop-maxFileBytes").fill("2")
  const valid = { name: "empty.csv", mimeType: "text/csv", buffer: Buffer.alloc(0) }
  await input.setInputFiles([valid, { ...valid, name: "measurement.csv", buffer: Buffer.from("a,b") }])
  await alert.waitFor()
  const rejected = await alert.innerText()
  assert.match(rejected, /File 2.*measurement\.csv.*size limit/)
  const empty = () => input.evaluate(el => el.files.length === 0 && el.validity.valueMissing)
  assert.ok(await empty(), "Rejected picker batch clears required native field")
  await input.setInputFiles(valid)
  await alert.waitFor({ state: "hidden" })
  assert.ok(await input.evaluate(el => el.checkValidity()))
  await page.locator("#clear-filedrop").click()
  await dropFile(page, input, true)
  const log = page.locator("#clear-filedrop").locator("xpath=../..").locator("pre")
  assert.match(await log.innerText(), /OnReject[\s\S]*OnFiles\(\)[\s\S]*OnChange\(0\)/)
  assert.ok(await input.evaluate(el=>el===document.activeElement))
  assert.equal(await alert.innerText(), rejected)
  assert.ok(await empty(), "Rejected drop clears required native field")
  await page.locator("#param-filedrop-validateFile").click()
  await input.setInputFiles({ ...valid, name: "no-extension" })
  await alert.waitFor()
  assert.match(await alert.innerText(), /no-extension.*CSV/i)
  await input.setInputFiles(valid)
  await alert.waitFor({ state: "hidden" })
}

async function uploadQueue(page) {
  const queue = page.locator("#demo-uploadqueue")
  const input = queue.locator('input[type="file"]')
  const rows = queue.getByRole("listitem")
  const start = queue.getByRole("button",{name:"Start queued files"})
  const file = {name:"notes.csv", mimeType:"text/csv",buffer:Buffer.from("1")}
  await page.locator("#param-uploadqueue-maxFiles").fill("2")
  await page.locator("#param-uploadqueue-validateFile").click()
  await input.setInputFiles({...file,name:"wrong.txt"})
  assert.match(await queue.getByRole("alert").innerText(),/wrong\.txt.*CSV/i)
  await input.setInputFiles(file)
  assert.equal(await rows.count(),2)
  await input.setInputFiles(file)
  assert.match(await queue.getByRole("alert").innerText(),/fewer files/)
  assert.equal(await rows.count(),2)
  const row = rows.last()
  const identity = await row.elementHandle()
  await start.press("Enter")
  assert.ok(await start.isDisabled())
  assert.match(await row.innerText(),/In progress/)
  const cancel = row.getByRole("button",{name:"Cancel file notes.csv"})
  await cancel.press("Enter")
  const retry = row.getByRole("button",{name:"Retry file notes.csv"})
  assert.ok(await retry.evaluate(el=>el===document.activeElement))
  await retry.press("Space")
  assert.ok(await cancel.evaluate(el=>el===document.activeElement))
  assert.ok(await row.evaluate((el,old)=>el===old,identity))
  await identity.dispose()
  await start.press("Enter")
  await cancel.press("Enter")
  await row.getByRole("button",{name:"Remove notes.csv"}).press("Enter")
  assert.ok(await queue.evaluate(el=>el===document.activeElement))
  assert.equal(await rows.count(),1)
  await input.setInputFiles(file)
  assert.equal(await rows.count(),2)
  await page.locator("#param-uploadqueue-disabled").click()
  assert.ok(await start.isDisabled())
  assert.ok(await input.isDisabled())
  await page.locator("#param-uploadqueue-disabled").click()
}

async function menuBarKeys(page, rtl = false) {
  const bar = page.locator("#demo-menubar")
  const toolbar = page.locator("#demo-toolbar")
  const first = page.locator("#file-trigger")
  const middle = page.locator("#reading-trigger")
  const last = page.locator("#view-trigger")
  const lock = page.locator("#param-menubar-lockMiddle")
  const forward = rtl ? "ArrowLeft" : "ArrowRight"
  const previous = rtl ? "ArrowRight" : "ArrowLeft"
  const focused = async button => {
    assert.ok(await button.evaluate(el => el.tabIndex === 0 && document.activeElement === el))
    assert.equal(await bar.locator('button[role=menuitem][tabindex="0"]').count(), 1)
  }
  assert.equal(await bar.getAttribute("role"), "menubar")
  assert.equal(await toolbar.getAttribute("role"), "toolbar")
  assert.equal(await toolbar.getAttribute("aria-orientation"), "horizontal")
  await first.press(forward)
  await focused(middle)
  await middle.press("Enter")
  assert.equal(await middle.getAttribute("aria-expanded"), "true")
  await lock.click()
  assert.ok(await middle.isDisabled())
  assert.equal(await middle.getAttribute("aria-expanded"), "false")
  await first.press(forward)
  await focused(last)
  await last.press(previous)
  await focused(first)
  await first.press("Enter")
  await page.keyboard.press(forward)
  assert.equal(await last.getAttribute("aria-expanded"), "true")
  assert.equal(await middle.getAttribute("aria-expanded"), "false")
  await page.keyboard.press("Escape")
  await focused(last)
  await lock.click()
  await last.press(previous)
  await focused(middle)
  await page.locator("#param-menubar-disabled").click()
  assert.equal(await bar.locator('button[tabindex="0"]').count(), 0)
  await page.locator("#param-menubar-disabled").click()
  assert.equal(await bar.locator('button[tabindex="0"]').count(), 1)
}

async function filterRemoval(page) {
  const filter = page.locator("#demo-filterbar")
  const search = filter.getByRole("searchbox")
  await filter.getByRole("button", {name:"Maya", exact:true}).press("Enter")
  assert.match(await filter.innerText(), /2 active filters/)
  await page.locator("header").getByText("ES",{exact:true}).click()
  assert.match(await filter.innerText(), /2 filtros activos/)
  await filter.getByRole("button",{name:"Quitar filtro: Maya"}).press("Enter")
  assert.ok(await search.evaluate(el=>el===document.activeElement))
  await page.locator("header").getByText("EN",{exact:true}).click()
  await filter.getByRole("button",{name:"Remove filter: This month"}).press("Space")
  assert.ok(await search.evaluate(el=>el===document.activeElement))
  await search.fill("late")
  await page.locator("#clear-filterbar").click()
  await search.press("Escape")
  const log=page.locator("#clear-filterbar").locator("xpath=../..").locator("pre")
  assert.equal(((await log.innerText()).match(/OnChange\(/g)||[]).length,1)
  await filter.getByRole("button",{name:"Needs review",exact:true}).press("Enter")
  await filter.getByRole("button",{name:"Clear filters"}).press("Enter")
  assert.ok(await search.evaluate(el=>el===document.activeElement))
  assert.equal(await search.inputValue(),"")
  await page.locator("#param-filterbar-preset").getByText("compact",{exact:true}).click()
  await page.locator("#clear-filterbar").click()
  await filter.getByRole("button",{name:"Remove filter: This month"}).press("Enter")
  const panel = page.getByRole("dialog",{name:"Transaction filters"})
  assert.equal(await panel.getByRole("button",{name:"This month",exact:true}).getAttribute("aria-pressed"),"false")
  await panel.getByRole("button",{name:"Discard changes"}).click()
  await filter.getByRole("button",{name:"Open filters"}).press("Enter")
  await panel.getByRole("button",{name:"Maya",exact:true}).press("Enter")
  await panel.getByRole("button",{name:"Apply filters"}).press("Enter")
  assert.match(await log.innerText(),/OnApply\(2 choices\)/)
  assert.equal(((await log.innerText()).match(/OnCancel\(/g)||[]).length,1)
}

// A normal inline span or anchor accepts transform keyframes but the browser
// ignores them. Seek the actual replay and check its box while text is visible.
async function inlineMotion(page) {
  for (const id of ["money", "link"]) {
    const choose = value => page.locator("#param-" + id + "-motion").getByRole("button", { name: value, exact: true }).click()
    for (const preset of ["fade", "scale", "rise", "drop", "left", "right"]) {
      await choose(preset)
      const result = await page.locator("#replay-" + id).evaluate((play, preset) => {
        const el = play.closest("section").querySelector('[data-motion="' + preset + '"]')
        play.click()
        const animation = el.getAnimations().find(a => a.constructor.name === "Animation")
        animation.pause()
        const duration = animation.effect.getTiming().duration
        animation.currentTime = duration / 4
        const start = el.getBoundingClientRect()
        const opacity = Number(getComputedStyle(el).opacity)
        animation.finish()
        const end = el.getBoundingClientRect()
        return { dx: start.x - end.x, dy: start.y - end.y, scale: start.width / end.width, opacity }
      }, preset)
      const { dx, dy, scale, opacity } = result
      const label = id + " " + preset + " " + JSON.stringify(result)
      assert.ok(opacity > 0 && opacity <= 1, label)
      if (preset === "fade") assert.ok(opacity < 1 && !dx && !dy && scale === 1, label)
      if (preset === "scale") assert.ok(scale < 0.98 && scale > 0.8, label)
      if (preset === "rise") assert.ok(dy > 3 && !dx, label)
      if (preset === "drop") assert.ok(dy < -3 && !dx, label)
      if (preset === "left") assert.ok(dx > 3 && !dy, label)
      if (preset === "right") assert.ok(dx < -3 && !dy, label)
    }
    await choose("Default")
  }
}

async function motionPresets(page) {
  const choose = (key, value) => page.locator("#param-button-" + key).getByRole("button", { name: value, exact: true }).click()
  const button = page.locator("#lab-button")
  const replay = page.locator("#replay-button")
  await choose("motionSpeed", "slow")
  await choose("motion", "fade")
  // The suite starts with reduced motion. Replaying should respect it too.
  await replay.click()
  const effects = () => button.evaluate(el => el.getAnimations().filter(a => a.constructor.name === "Animation").length)
  assert.equal(await effects(), 0)
  await page.emulateMedia({ reducedMotion: "no-preference" })
  await inlineMotion(page)
  for (const preset of ["fade", "scale", "rise", "drop", "left", "right"]) {
    await choose("motion", preset)
    await page.locator('#lab-button[data-motion="' + preset + '"]').waitFor()
    const result = await replay.evaluate(async play => {
      const target = document.querySelector("#lab-button")
      target.focus({ preventScroll: true })
      play.click()
      play.click()
      await new Promise(requestAnimationFrame)
      const runs = target.getAnimations().filter(a => a.constructor.name === "Animation")
      const effect = runs[0]?.effect
      const first = effect?.getKeyframes()[0]
      return [runs.length, target === document.activeElement, effect?.getTiming().duration, first?.opacity,
        first?.transform ?? first?.translate ?? first?.scale ?? null]
    })
    const movement = result.pop()
    assert.deepEqual(result, [1, true, 240, "0"], preset)
    if (preset === "fade") assert.equal(movement, null)
    else assert.ok(movement, preset)
  }
  await page.emulateMedia({ reducedMotion: "reduce" })
  await page.waitForFunction(() => !document.querySelector("#lab-button").getAnimations().some(a => a.constructor.name === "Animation"))
  await choose("motion", "none")
  assert.equal(await replay.count(), 0)
  assert.equal(await button.getAttribute("data-motion"), null)
  await choose("motionSpeed", "Default")
  await choose("motion", "Default")
}

async function fractionalRating(page) {
  const toggle = page.locator("#param-rating-fractional")
  await toggle.click()
  const score = page.locator("#lab-rating")
  const start = score.getByRole("radio", { name: "3.5 of 5", exact: true })
  await start.press("ArrowLeft")
  const previous = score.getByRole("radio", { name: "3 of 5", exact: true })
  assert.equal(await previous.getAttribute("aria-checked"), "true")
  assert.equal(await previous.evaluate(el => el === document.activeElement), true)
  assert.equal(await start.textContent(), "\u2661")
  await previous.press("ArrowRight")
  assert.equal(await start.textContent(), "\u2665")
  await start.press("Delete")
  assert.equal(await score.locator('[aria-checked="true"]').count(), 0)
  await toggle.click()
}

async function interactions(page) {
  const $ = selector => page.locator(selector)
  await open(page, "/widgets?q=VirtualList")
  // Exercise both permission outcomes without changing the system clipboard.
  await page.evaluate(() => {
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: {
        async writeText(text) {
          if (window.copiedCode) throw new DOMException("Denied", "NotAllowedError")
          window.copiedCode = text
        },
      },
    })
  })
  const copy = $("#copy-virtuallist")
  await copy.click()
  await page.getByText("Code copied", { exact: true }).first().waitFor()
  assert.match(await page.evaluate(() => window.copiedCode), /widgets\.VirtualList\(/)
  await copy.click()
  await page.getByText(/Could not copy/).first().waitFor()
  assert.equal((await copy.innerText()).trim(), "Copy code")
  const list = $("#demo-virtuallist")
  const search = $("#wb-search")
  assert.equal(await $("#demo-form").count(), 0)
  assert.equal(await list.getByRole("option").count(), 9)
  await list.press("ArrowDown")
  assert.equal(await list.getAttribute("aria-activedescendant"), "demo-virtuallist-option-3")
  assert.ok(await list.evaluate(el => el.matches(":focus-visible") && getComputedStyle(el).outlineStyle !== "none"))
  await list.press("End")
  await list.press("Enter")
  const last = $("#demo-virtuallist-option-10000")
  await last.waitFor()
  assert.equal(await last.getAttribute("aria-selected"), "true")
  assert.ok(await last.evaluate(el => {
    const box = el.closest("[role=listbox]").getBoundingClientRect()
    const row = el.getBoundingClientRect()
    return row.top >= box.top - 1 && row.bottom <= box.bottom + 1
  }), "Last option should be in the viewport")
  assert.ok(await list.getByRole("option").count() <= 13)
  await search.fill("Form")
  await $("#demo-form").waitFor()
  const range = $("#demo-form-range")
  await range.fill("")
  await range.press("-")
  // Text-backed number fields preserve incomplete input for form validation.
  assert.equal(await range.inputValue(), "-")
  await range.press("Enter")
  assert.equal(await range.getAttribute("aria-invalid"), "true")
  await range.fill("")
  await range.press("Backspace")
  await range.press("Enter")
  assert.equal(await range.getAttribute("aria-invalid"), "false")
  const typed = $("#demo-typed-record")
  const limit = $("#demo-typed-record-limit")
  await limit.fill("-")
  await limit.press("Enter")
  assert.equal(await limit.getAttribute("aria-invalid"), "true")
  assert.ok(await limit.evaluate(el => document.activeElement === el))
  const errorID = await limit.getAttribute("aria-describedby")
  assert.equal(await page.locator("#" + errorID).textContent(), "Enter a number.")
  await limit.fill("12.75")
  await $("#demo-typed-record-confirmed").uncheck()
  await $("#demo-typed-record-checked").fill("2026-12-21")
  await typed.locator('button[type="submit"]').click()
  await $("#demo-typed-result").getByText("Saved limit 12.75").waitFor()
  await typed.getByRole("button", { name: "Reset" }).click()
  assert.equal(await limit.inputValue(), "25")
  assert.ok(await $("#demo-typed-record-confirmed").isChecked())
  assert.equal(await $("#demo-typed-record-checked").inputValue(), "2026-12-20")
  assert.equal(await $("#demo-typed-result").textContent(), "")
  await search.fill("")
  await last.waitFor()
  await page.emulateMedia({ reducedMotion: "no-preference" })
  const popover = $("#demo-popover")
  const panel = $("#demo-popover-panel")
  for (const preset of ["scale", "rise", "none"]) {
    await $("#param-popover-motion").getByRole("button", { name: preset, exact: true }).click()
    await popover.press("Enter")
    await panel.waitFor()
    await panel.evaluate(async el => {
      await Promise.all(el.getAnimations().map(a => a.finished))
      // Presence updates the placement in the animation's finish callback.
      await new Promise(requestAnimationFrame)
    })
    const box = await panel.boundingBox()
    const anchor = await popover.boundingBox()
    assert.ok(box.x < anchor.x + anchor.width && box.x + box.width > anchor.x, preset + " keeps popup aligned")
    assert.ok(Math.min(Math.abs(box.y - anchor.y - anchor.height), Math.abs(anchor.y - box.y - box.height)) < 8,
      preset + " keeps popup beside its trigger")
    await page.keyboard.press("Escape")
    await panel.waitFor({ state: "detached" })
    assert.ok(await popover.evaluate(el => document.activeElement === el))
  }
  await $("#param-menu-motion").getByRole("button", { name: "scale", exact: true }).click()
  await $("#sample-actions").press("Enter")
  const menus = $("#demo-menu").getByRole("menu")
  await menus.first().and($('[data-popup-settled="true"]')).waitFor()
  await menus.first().evaluate(el => Promise.all(el.getAnimations().map(a => a.finished)))
  assert.equal(await menus.first().evaluate(el => getComputedStyle(el).transform), "none")
  await $("#demo-menu").getByText("Units", { exact: true }).click()
  await menus.nth(1).and($('[data-popup-settled="true"]')).waitFor()
  await menus.nth(1).evaluate(el => Promise.all(el.getAnimations().map(a => a.finished)))
  const parentBox = await menus.first().boundingBox()
  const childBox = await menus.nth(1).boundingBox()
  assert.ok(childBox.x >= parentBox.x + parentBox.width - 2, "Nested menu escapes its scrolling parent")
  await page.keyboard.press("Escape")
  await page.keyboard.press("Escape")
  await menus.first().waitFor({ state: "detached" })
  await page.emulateMedia({ reducedMotion: "reduce" })
  await $("#param-menu-motion").getByRole("button", { name: "Default", exact: true }).click()
  await $("#param-spinner-showLabel").click()
  await $("#param-spinner-still").click()
  for (const id of ["spinner", "skeleton", "statuspipeline"]) {
    await $("#param-" + id + "-label").fill("")
  }
  assert.equal(await $("#demo-spinner [data-still]").evaluate(el => getComputedStyle(el).animationName), "none")
  assert.equal(await $("#demo-divider").ariaSnapshot(), "- separator: or")
  const command = "go get example.org/" + "long-path/".repeat(16) + "module@latest"
  await $("#param-copyfield-value").fill(command)
  const copyField = $("#demo-copyfield-button")
  await copyField.click()
  await page.getByText("The browser blocked the copy. Select the text and copy it yourself.", { exact: true }).first().waitFor()
  await page.evaluate(() => { delete window.copiedCode })
  await copyField.click()
  await page.getByText("Copied to the clipboard.", { exact: true }).first().waitFor()
  assert.equal(await page.evaluate(() => window.copiedCode), command)
  await fileSelection(page, "demo-filedrop-input", "filedrop", "readings")
  await fileRejection(page)
  await uploadQueue(page)
  assert.equal(await last.getAttribute("aria-selected"), "true")
  await list.press("Home")
  await $("#demo-virtuallist-option-1").waitFor()
  const box = $("#demo-datatable tbody input").first()
  await box.check()
  assert.ok(await box.evaluate(el => document.activeElement === el))
  await $("#demo-datatable-f-state").selectOption({ index: 1 })
  await $("#demo-datatable-f-state").selectOption({ index: 0 })
  assert.ok(await box.isChecked())
  const grid = $("#demo-datatable")
  const windowed = grid.locator('div[data-windowed="true"]')
  await $("#param-datatable-source").getByText("keyed", { exact: true }).click()
  const billTable = grid.locator('table[aria-rowcount="10002"]')
  await billTable.waitFor()
  const total = grid.locator("tfoot tr")
  assert.equal(await total.getAttribute("aria-rowindex"), "10002")
  assert.match(await total.innerText(), /499950\.00/)
  const mounted = billTable.locator("tbody tr[aria-rowindex]")
  assert.ok(await mounted.count() <= 20, "10,000 bills must stay windowed")
  // Two interior jumps leave both spacers mounted. Row counts alone cannot
  // detect a stale spacer that paints the entire window blank.
  const fullHeight = await windowed.evaluate(el => el.scrollHeight)
  for (const fraction of [0.1, 0.5, 0.8, 1, 0.25]) {
    await windowed.evaluate((el, ratio) => { el.scrollTop = ratio * (el.scrollHeight - el.clientHeight) }, fraction)
    await page.waitForFunction(ratio => {
      const el = document.querySelector("#demo-datatable div[data-windowed=true]")
      const box = el.getBoundingClientRect()
      const rows = Array.from(el.querySelectorAll("tbody tr[aria-rowindex]"))
      const center = (box.top + box.bottom) / 2
      return rows.some(row => {
        const r = row.getBoundingClientRect()
        return r.top <= center && r.bottom >= center && Math.abs(+row.getAttribute("aria-rowindex") - 10000 * ratio) < 20
      })
    }, fraction)
    assert.ok(Math.abs(await windowed.evaluate(el => el.scrollHeight) - fullHeight) <= 2, "Scroll height should stay stable")
    assert.ok(await mounted.count() <= 20)
    if (fraction === 1) assert.match(await mounted.last().innerText(), /Bill 10000/)
  }
  await windowed.press("End")
  const lastBill = billTable.locator('tr[aria-rowindex="10001"]')
  await lastBill.waitFor()
  assert.match(await lastBill.innerText(), /Bill 10000/)
  assert.ok(await lastBill.evaluate(el => document.activeElement === el), "End focuses the last bill")
  await page.keyboard.press("ArrowUp")
  assert.equal(await page.locator(":focus").getAttribute("aria-rowindex"), "10000")
  await page.keyboard.press("Home")
  assert.equal(await page.locator(":focus").getAttribute("aria-rowindex"), "2")
  for (const key of ["PageDown", "ArrowUp", "PageUp"]) await page.keyboard.press(key)
  await page.waitForFunction(() => {
    const el = document.querySelector("#demo-datatable div[data-windowed=true]")
    const row = document.activeElement
    return row.getAttribute("aria-rowindex") === "2" &&
      row.getBoundingClientRect().top >= el.querySelector("thead th").getBoundingClientRect().bottom - 1
  })
  await windowed.evaluate(el => el.scrollIntoView({ block: "center" }))
  await windowed.press("End")
  await lastBill.waitFor()
  const sortBills = billTable.locator("thead button").first()
  assert.match(await sortBills.innerText(), /Bill/)
  // Locator.click scrolls a sticky button towards the center of the
  // viewport, changing which bill is anchored before the click.
  const headerBox = await sortBills.boundingBox()
  await page.mouse.click(headerBox.x + headerBox.width / 2, headerBox.y + headerBox.height / 2)
  await billTable.locator('thead th[aria-sort="ascending"]').waitFor()
  const anchoredBill = mounted.filter({ hasText: "Bill 10000" })
  await anchoredBill.waitFor()
  assert.ok(await anchoredBill.evaluate(row => {
    const box = row.closest("div[data-windowed]").getBoundingClientRect()
    const bounds = row.getBoundingClientRect()
    return bounds.bottom > box.top && bounds.top < box.bottom
  }), "Sorting keeps the keyboard anchor in view")
  const loadingNames = {
    ES: ["Cargando", "Estado de las etapas"],
    AR: ["\u062c\u0627\u0631\u064d \u0627\u0644\u062a\u062d\u0645\u064a\u0644", "\u062d\u0627\u0644\u0629 \u0627\u0644\u0645\u0631\u0627\u062d\u0644"],
    EN: ["Loading", "Stage status"],
  }
  for (const [lang, label] of [["ES", "Factura"], ["AR", "\u0641\u0627\u062a\u0648\u0631\u0629"], ["EN", "Bill"]]) {
    await page.locator("header").getByText(lang, { exact: true }).click()
    await mounted.filter({ hasText: label + " 10000" }).waitFor()
    const [loading, group] = loadingNames[lang]
    assert.equal(await $("#demo-spinner").ariaSnapshot(), "- status: " + loading)
    assert.equal(await $("#demo-skeleton").ariaSnapshot(), "- text: " + loading)
    assert.equal(await $("#demo-statuspipeline").getAttribute("aria-label"), group)
  }
  await $("#demo-datatable-search").fill("Bill 9876")
  await grid.locator('table[aria-rowcount="3"]').waitFor()
  assert.match(await grid.locator("tbody").innerText(), /Bill 9876/)
  assert.match(await total.innerText(), /499950\.00/)
  await $("#demo-datatable-search").fill("")
  await billTable.waitFor()
  await $("#param-datatable-source").getByText("slice", { exact: true }).click()
  await $("#param-toaster-motion").getByRole("button", { name: "rise", exact: true }).click()
  await $("#replay-toaster").click()
  await $("#demo-toaster [data-toast-level]").waitFor()
  await $("#replay-toaster").click()
  assert.equal(await $("#demo-toaster [data-toast-level]").count(), 1)
  await $("#param-toaster-motion").getByRole("button", { name: "Default", exact: true }).click()
  await $("#demo-toaster-show").click()
  const previewToast = $('#modal-root [id^="demo-toaster-"][data-toast-level]')
  await previewToast.waitFor()
  await $("#demo-toaster-clear").click()
  await previewToast.waitFor({ state: "detached" })
  await $("#demo-tabs-limits").click()
  for (const id of ["sample-actions", "file-trigger", "view-trigger"]) {
    const trigger = $("#" + id)
    await trigger.press("Enter")
    await page.waitForFunction(id => {
      const el = document.getElementById(id)
      const panel = document.getElementById(el?.getAttribute("aria-controls"))
      return panel?.getAttribute("role") === "menu" && panel.getAttribute("aria-labelledby") === id
    }, id)
    assert.equal(await trigger.count(), 1)
    await page.keyboard.press("Escape")
    await page.waitForFunction(id => document.activeElement?.id === id, id)
  }
  const target = $("#demo-contextmenu [role=group]")
  await target.click({ button: "right" })
  await $("#demo-contextmenu [role=menuitem]").first().click()
  await page.locator("pre").filter({ hasText: 'Items.OnSelect "zero"' }).first().waitFor()
  await target.press("Shift+F10")
  await $("#demo-contextmenu [role=menu]").waitFor()
  await page.keyboard.press("Escape")
  await $("#demo-contextmenu [role=menu]").waitFor({ state: "detached" })
  await $("#param-contextmenu-disabled").click()
  assert.equal(await target.getAttribute("aria-disabled"), "true")
  await target.dispatchEvent("contextmenu")
  assert.equal(await $("#demo-contextmenu [role=menu]").count(), 0)
  await $("#param-contextmenu-disabled").click()
  assert.equal(await target.getAttribute("aria-haspopup"), "menu")
  await menuBarKeys(page)
  await dates(page)
  await filterRemoval(page)
  await importReview(page)
  await reviewQueue(page)
  const tree = $("#demo-tree [role=treeitem]")
  await tree.first().press("g")
  assert.ok(await tree.nth(2).evaluate(el => document.activeElement === el))
  await tree.nth(2).press("ArrowRight")
  await page.locator("header").getByText("ES", { exact: true }).click()
  assert.equal(await tree.nth(2).getAttribute("aria-expanded"), "true")
  assert.equal(await $("#demo-tabs-limits").getAttribute("aria-selected"), "true")

  await open(page, "/controls")
  await motionPresets(page)
  // Use a separate form to test the native form attribute across lab panels.
  await page.evaluate(() => {
    const form = document.createElement("form")
    form.id = "preferences-test"
    document.body.append(form)
  })
  const preferences = $("#preferences-test")
  const action = $("#lab-button")
  await preferences.evaluate(form => form.addEventListener("submit", event => {
    event.preventDefault()
    window.actions = [...new FormData(form, event.submitter)]
  }))
  await $("#param-button-type").getByText("submit", { exact: true }).click()
  for (const [name, value] of Object.entries({ name: "intent", value: "save", form: "preferences-test" })) {
    await $("#param-button-" + name).fill(value)
  }
  for (const option of ["flat", "leading", "trailing", "busy"]) await $("#param-button-" + option).click()
  assert.equal(await action.getAttribute("aria-busy"), "true")
  assert.ok(await action.isDisabled())
  await action.evaluate(el => el.click())
  assert.equal(await page.evaluate(() => window.actions), undefined)
  await $("#param-button-busy").click()
  assert.ok(await action.isEnabled())
  await action.press("Enter")
  assert.deepEqual(await page.evaluate(() => window.actions), [["intent", "save"]])
  await $("#param-button-confirmLabel").fill("Confirm save")
  await page.evaluate(() => { window.actions = undefined })
  await action.press("Enter")
  assert.equal(await page.evaluate(() => window.actions), undefined)
  await action.press("Enter")
  assert.deepEqual(await page.evaluate(() => window.actions), [["intent", "save"]])
  await $("#param-button-form").fill("")
  await $("#param-radio-live").click()
  await $("#param-radio-required").click()
  const radio = $("#lab-radio")
  const readGroup = () => radio.evaluate(group => {
    const form = document.createElement("form")
    form.append(group.cloneNode(true))
    return [form.checkValidity(), [...new FormData(form)]]
  })
  assert.deepEqual(await readGroup(), [true, [["plan", "standard"]]])
  const refresh = page.getByRole("button", {name: "Toggle Standard plan"})
  await refresh.click()
  assert.deepEqual(await readGroup(), [false, []])
  assert.ok(await refresh.evaluate(el => el === document.activeElement))
  await radio.locator("input").first().press("Space")
  assert.deepEqual(await readGroup(), [true, [["plan", "basic"]]])
  await refresh.click()
  assert.deepEqual(await readGroup(), [true, [["plan", "basic"]]])
  const submitted = () => preferences.evaluate(form => [...new FormData(form)])
  await $("#param-checkbox-form").fill("preferences-test")
  await $("#param-switch-form").fill("preferences-test")
  await $("#param-checkbox-required").click()
  assert.equal(await preferences.evaluate(form => form.checkValidity()), false)
  const consent = $("#lab-checkbox")
  const autosave = $("#lab-switch")
  await consent.press("Space")
  assert.deepEqual(await submitted(), [["updates", "yes"], ["autosave", "yes"]])
  await $("#param-checkbox-mixed").click()
  assert.equal(await consent.getAttribute("aria-checked"), "mixed")
  assert.deepEqual(await submitted(), [["autosave", "yes"]])
  await consent.click()
  assert.equal(await consent.getAttribute("aria-checked"), "true")
  await $("#param-checkbox-disabled").click()
  assert.deepEqual(await submitted(), [["autosave", "yes"]])
  await $("#param-checkbox-disabled").click()
  for (const lock of ["readOnly", "pending"]) {
    await $("#param-switch-" + lock).click()
    await autosave.press("Space")
    assert.equal(await autosave.getAttribute("aria-checked"), "true")
    await $("#param-switch-" + lock).click()
  }
  await autosave.press("Space")
  assert.deepEqual(await submitted(), [["updates", "yes"]])
  await preferences.evaluate(form => form.reset())
  assert.equal(await consent.getAttribute("aria-checked"), "false")
  assert.equal(await autosave.getAttribute("aria-checked"), "true")
  assert.deepEqual(await submitted(), [["autosave", "yes"]])
  await preferences.evaluate(form => form.remove())
  const summary = $("#lab-disclosure summary")
  await $("#param-disclosure-disabled").click()
  assert.equal(await summary.getAttribute("aria-disabled"), "true")
  await summary.press("Enter")
  assert.equal(await $("#lab-disclosure").getAttribute("open"), null)
  await summary.click()
  assert.equal(await $("#lab-disclosure").getAttribute("open"), null)
  await $("#param-disclosure-disabled").click()
  await summary.press("Space")
  assert.notEqual(await $("#lab-disclosure").getAttribute("open"), null)
  await fileSelection(page, "lab-file", "file", "attachments")
  await fileFieldRejection(page)
  const number = $("#lab-number")
  await number.fill("1.05")
  await number.press("End")
  await number.press("Backspace")
  await number.press("7")
  assert.equal(await number.inputValue(), "1.07")
  await fractionalRating(page)
  await $("#param-range-step").getByText("0.1", { exact: true }).click()
  await $("#param-range-locked").click()
  const lower = $("#lab-range-low")
  const upper = $("#lab-range-high")
  await lower.press("ArrowRight")
  assert.equal(await lower.inputValue(), "25.1")
  assert.equal(await upper.inputValue(), "75.1")
  await $("#clear-range").click()
  await lower.scrollIntoViewIfNeeded()
  const track = await lower.boundingBox()
  const y = track.y + track.height / 2
  await page.mouse.move(track.x + track.width * 0.25, y)
  await page.mouse.down()
  await page.mouse.move(track.x + track.width * 0.45, y, { steps: 6 })
  await page.mouse.up()
  const rangeLog = $("#clear-range").locator("xpath=../..").locator("pre")
  await rangeLog.filter({ hasText: "OnChange(" }).waitFor()
  assert.equal((await rangeLog.innerText()).match(/OnChange\(/g)?.length, 1)
  assert.ok(Number(await lower.inputValue()) > 30)
  assert.equal(Math.round(10 * (Number(await upper.inputValue()) - Number(await lower.inputValue()))), 500)
  await $("#param-select-clearable").click()
  const select = $("#lab-select")
  await select.selectOption({ index: 1 })
  await $("#lab-select-clear").click()
  assert.equal(await select.inputValue(), "")
  await $("#param-select-searchable").click()
  await select.press("ArrowDown")
  await select.press("Enter")
  assert.ok(await select.inputValue())
  await $("#lab-select-clear").click()
  assert.equal(await select.inputValue(), "")
  await $("#param-select-searchable").click()
  await $("#param-select-optionsFn").click()
  await select.selectOption("mc")
  const caliper = select.locator('option[value="cp"]')
  assert.ok(await caliper.isDisabled())
  await $("#param-select-available").click()
  assert.ok(await caliper.isEnabled())
  assert.equal(await select.inputValue(), "mc")
  await $("#lab-select-clear").click()
  assert.equal(await select.inputValue(), "")
  await $("#param-select-searchable").click()
  await select.fill("Cal")
  await select.press("ArrowDown")
  // Simulate a background availability refresh without blurring the field.
  await $("#param-select-available").evaluate(el => el.click())
  await page.waitForFunction(() => document.activeElement?.id === "lab-select")
  assert.equal(await select.inputValue(), "Cal")
  assert.equal(await select.getAttribute("aria-expanded"), "true")
  assert.ok(await select.evaluate(el => {
    const active = el.getAttribute("aria-activedescendant")
    return !active || document.getElementById(active)?.getAttribute("aria-disabled") === "false"
  }))
  await $("#param-select-available").evaluate(el => el.click())
  await select.press("ArrowDown")
  await select.press("Enter")
  assert.equal(await select.inputValue(), "Caliper")
  await inlineControls(page)
  await suggestionControls(page)
}

async function layoutRecipes(page) {
  await open(page, "/layouts")
  const $ = selector => page.locator(selector)
  const preview = $("#layout-preview")
  const tracks = preview.locator("[data-columns]")
  const code = $("#layout-code pre")
  const press = async id => {
    const button = $("#layout-" + id)
    await button.press("Space")
    assert.equal(await button.getAttribute("aria-pressed"), "true")
    assert.ok(await button.evaluate(el => el.matches(":focus-visible") && getComputedStyle(el).outlineStyle !== "none"))
  }
  const motion = async el => el.evaluate(node => getComputedStyle(node).transitionDuration.split(",").some(t => parseFloat(t) > 0))
  for (const [width, columns] of [["wide", 4], ["medium", 2], ["narrow", 1]]) {
    await press("width-" + width)
    assert.equal(await tracks.evaluate(el => getComputedStyle(el).gridTemplateColumns.split(" ").length), columns)
    assert.equal(await tracks.locator("[data-span]").count(), 6)
    assert.equal(await tracks.evaluate(el => el.scrollWidth <= el.clientWidth), true)
  }
  await press("pattern-form")
  const field = preview.locator("input").first()
  await field.fill("Ada")
  await press("gap-lg")
  await press("width-wide")
  assert.equal(await field.inputValue(), "Ada")
  assert.match(await code.innerText(), /Gap: widgets.GapLG/)
  assert.match(await code.innerText(), /Full: true/)
  assert.match(await code.innerText(), /Value: rx\.New\(""\)/)
  assert.ok(await preview.locator("textarea").isVisible())
  await page.evaluate(() => Object.defineProperty(navigator, "clipboard", {
    configurable: true, value: { async writeText(text) { window.copiedCode = text } },
  }))
  await $("#layout-code button").first().press("Enter")
  assert.equal(await page.evaluate(() => window.copiedCode), await code.textContent())
  await press("pattern-sidebar")
  assert.match(await code.innerText(), /Span: 3/)
  assert.ok(await preview.locator("svg").first().isVisible())
  await press("pattern-cards")
  assert.equal(await tracks.getAttribute("data-columns"), "0")
  await press("pattern-filters")
  assert.match(await code.innerText(), /widgets\.Stack\(/)
  const chip = preview.locator("button").first()
  await chip.press("Space")
  await press("gap-sm")
  assert.equal(await chip.getAttribute("aria-pressed"), "false")
  await press("pattern-landing")
  await press("width-narrow")
  assert.match(await code.innerText(), /widgets\.Hero\(/)
  assert.ok(await preview.locator("h3").first().innerText())
  assert.ok(await preview.locator("svg").first().isVisible())
  assert.ok(await preview.evaluate(el => el.scrollWidth <= el.clientWidth))
  const notice = preview.locator("[data-sticky]")
  await notice.getByRole("button").click()
  await notice.waitFor({state:"hidden"})
  const choice = $("#layout-pattern-form")
  assert.equal(await motion(choice), false)
  await page.emulateMedia({ reducedMotion: "no-preference" })
  assert.equal(await motion(choice), true)
  await press("pattern-form")
  assert.equal(await field.inputValue(), "Ada")
  await page.locator("header").getByText("AR", { exact: true }).click()
  assert.equal(await field.inputValue(), "Ada")
  assert.match(await code.innerText(), /[\u0600-\u06ff]/)
}

async function layouts(page) {
  for (const path of routes) {
    await open(page, path)
    for (const language of ["EN", "ES", "AR"]) {
      await page.locator("header").getByText(language, { exact: true }).click()
      await page.waitForFunction(code => document.documentElement.lang === code, language.toLowerCase())
      assert.equal(await page.locator("html").getAttribute("dir"), language === "AR" ? "rtl" : "ltr")
      const modes = new Set()
      for (let i = 0; i < 3; i++) {
        await page.locator("#mode-toggle").click()
        const theme = await page.locator("[data-page]").getAttribute("data-theme")
        modes.add(theme)
        for (const width of [320, 375, 768, 1280, 1920]) {
          await page.setViewportSize({ width, height: 900 })
          const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
          assert.ok(overflow <= 0, [path, language, theme, width, overflow].join(" "))
          if (path === "/layouts") {
            assert.ok(await page.locator("header nav a").last().evaluate(el => {
              const rect = el.getBoundingClientRect()
              return rect.left >= 0 && rect.right <= innerWidth
            }), "Layout navigation must be visible on small screens")
          }
        }
      }
      assert.deepEqual(modes, new Set(["light", "dark", "contrast"]))
    }
    console.log("Layout passed", path)
  }
}

async function touchExamples() {
  const page = await browser.newPage({ baseURL, hasTouch: true, reducedMotion: "reduce", viewport: { width: 375, height: 830 } })
  page.setDefaultTimeout(10000)
  page.on("pageerror", error => errors.push(error.message))
  const $ = selector => page.locator(selector)
  for (const path of ["/controls", "/widgets", "/charts"]) {
    await open(page, path)
    await page.locator("header").getByText("AR", {exact: true}).tap()
    await page.waitForFunction(() => document.documentElement.dir === "rtl")
    for (let i = 0; i < 3 && await $("[data-page]").getAttribute("data-theme") !== "contrast"; i++) {
      await $("#mode-toggle").tap()
    }
    assert.equal(await $("[data-page]").getAttribute("data-theme"), "contrast")
    if (path === "/controls") {
      await inlineControls(page, true)
      const masked = $("#lab-maskedinput")
      await masked.fill("12345678")
      assert.equal(await masked.inputValue(), "1234-5678")
      await masked.evaluate(el => el.setSelectionRange(5,5))
      await masked.press("Backspace")
      assert.equal(await masked.inputValue(), "1235-678")
      assert.equal(await masked.evaluate(el => el.selectionStart), 3)
      await masked.press("Delete")
      assert.equal(await masked.inputValue(), "1236-78")
      await masked.evaluate(el => {
        el.dispatchEvent(new CompositionEvent("compositionstart", {bubbles:true}))
        el.value = "9876x54"
        el.dispatchEvent(new InputEvent("input", {bubbles:true,isComposing:true}))
      })
      assert.equal(await masked.inputValue(), "9876x54")
      await masked.dispatchEvent("compositionend")
      assert.equal(await masked.inputValue(), "9876-54")

      const text = $("#lab-textfield")
      await $("#param-textfield-kind").getByText("password", {exact:true}).tap()
      await $("#param-textfield-prefix").fill("USD")
      await $("#param-textfield-revealable").tap()
      await text.fill("12.34")
      const actions = $('button[aria-controls="lab-textfield"]')
      await $('button[aria-controls="lab-textfield"][aria-pressed]').tap()
      assert.equal(await text.getAttribute("type"), "text")
      assert.equal(await text.inputValue(), "12.34")
      await actions.first().press("Enter")
      assert.equal(await text.inputValue(), "")
      await $("#param-textfield-multiline").tap()
      await $("#param-textfield-autoGrow").tap()
      await $("#param-textfield-maxLength").getByText("120", {exact:true}).tap()
      const height = (await text.boundingBox()).height
      await text.fill("first\nsecond\nthird\nfourth\nfifth\nsixth\nseventh")
      await page.waitForFunction(h => document.getElementById("lab-textfield").offsetHeight > h, height)
      const slider = $("#lab-slider")
      for (const orientation of ["horizontal","vertical"]) {
        await $("#param-slider-orientation").getByText(orientation, {exact:true}).tap()
        await slider.press("Home")
        assert.equal(await slider.inputValue(), "0")
        await slider.press(orientation === "horizontal" ? "ArrowLeft" : "ArrowUp")
        assert.equal(await slider.inputValue(), "1")
        await slider.press("End")
        assert.equal(await slider.inputValue(), "100")
      }
      await $("#param-range-locked").tap()
      const low = $("#lab-range-low")
      const high = $("#lab-range-high")
      const width = Number(await high.inputValue()) - Number(await low.inputValue())
      for (const [thumb, key] of [[low, "End"], [high, "Home"]]) {
        await thumb.press(key)
        assert.equal(Number(await high.inputValue()) - Number(await low.inputValue()), width)
        assert.ok(await thumb.evaluate(el => el === document.activeElement))
      }
      await $("#param-search-debounce").getByText("300", { exact: true }).tap()
      const search = $("#lab-search")
      const searchLog = $("#clear-search").locator("xpath=../..").locator("pre")
      await search.focus()
      await search.dispatchEvent("compositionstart")
      await search.fill("draft")
      await search.press("Enter")
      await search.press("Escape")
      await delay(400)
      assert.equal(await search.inputValue(), "draft")
      assert.doesNotMatch(await searchLog.innerText(), /OnSearchReason/)
      await search.dispatchEvent("compositionend")
      await search.press("Enter")
      await delay(400)
      assert.match(await searchLog.innerText(), /OnSearchReason\("draft", enter\)/)
      assert.doesNotMatch(await searchLog.innerText(), /debounce/)
      await search.press("Escape")
      assert.match(await searchLog.innerText(), /OnSearchReason\("", clear\)/)
      const amount = $("#lab-currency")
      await amount.tap()
      await amount.fill("90071992547409.93")
      const output = $("#control-currency")
      assert.match(await output.innerText(), /9007199254740993/)
      await amount.fill("1.234")
      assert.equal(await amount.getAttribute("aria-invalid"), "true")
      assert.match(await output.innerText(), /9007199254740993/)
      await amount.fill("1.2")
      assert.equal(await amount.getAttribute("aria-invalid"), "false")
      assert.match(await output.innerText(), /1\.20 USD/)
      await $("#param-currency-locale").getByText("ar", {exact: true}).tap()
      await amount.fill("\u0661\u066c\u0662\u0663\u0664\u066b\u0665")
      assert.match(await output.innerText(), /123450/)
    } else if (path === "/widgets") {
      await menuBarKeys(page, true)
      await touchImport(page)
      await reviewQueue(page, true)
      await editors(page)
      await nodes(page)
      await $("#demo-statuspipeline").getByRole("button").press("Enter")
      const log = $("#clear-statuspipeline").locator("xpath=../..").locator("pre")
      assert.match(await log.innerText(), /OnAction\(transport, retry\)/)
      await $("#param-popover-customTrigger").tap()
      const pop = $("#demo-popover")
      // A second opening takes a different path from the first, so check both.
      for (let i = 0; i < 2; i++) {
        await pop.press("Enter")
        assert.equal(await pop.getAttribute("aria-expanded"), "true")
        const id = "#" + await pop.getAttribute("aria-controls")
        const box = await $(id).boundingBox()
        assert.ok(box && box.x >= -1 && box.x + box.width <= 376, `popover opening ${i + 1} is at ${JSON.stringify(box)}`)
        await page.keyboard.press("Escape")
        await $(id).waitFor({ state: "detached" })
      }
      assert.ok(await pop.evaluate(el => el === document.activeElement))
      await $("#param-hovercard-triggerMode").getByText("press", {exact:true}).tap()
      const hover = $("#demo-hovercard")
      await hover.focus()
      await hover.tap()
      assert.equal(await hover.getAttribute("aria-expanded"), "true")
      await page.keyboard.press("Escape")
      assert.equal(await hover.getAttribute("aria-expanded"), "false")
      const row = $("#demo-recordrow-edit")
      await row.tap()
      assert.equal(await row.getAttribute("aria-expanded"), "true")
      await $("#demo-recordrow-editor input").first().waitFor()
      await row.press("Enter")
      assert.equal(await row.getAttribute("aria-expanded"), "false")
      const facets = $("#demo-filterbar button[aria-pressed]")
      for (const facet of [facets.first(), facets.nth(2)]) {
        const previous = await facet.getAttribute("aria-pressed")
        await facet.tap()
        assert.notEqual(await facet.getAttribute("aria-pressed"), previous)
        await facet.press("Enter")
        assert.equal(await facet.getAttribute("aria-pressed"), previous)
      }
      const allocations = $("#demo-repeater")
      const names = allocations.locator('input[id^="allocation-name-"]')
      await names.nth(1).fill("edited utilities")
      await allocations.locator("button").nth(1).tap()
      assert.equal(await names.first().inputValue(), "edited utilities")
      await allocations.locator("button").nth(1).press("Enter")
      assert.equal(await names.nth(1).inputValue(), "edited utilities")
      const month = $("#demo-calendar")
      const monthActions = month.getByRole("button")
      const initial = await month.innerText()
      await monthActions.nth(1).tap()
      assert.notEqual(await month.innerText(), initial)
      await monthActions.first().press("Enter")
      assert.equal(await month.innerText(), initial)
      const owners = $("#demo-avatargroup")
      await owners.tap()
      assert.equal(await owners.getAttribute("aria-expanded"), "true")
      await page.keyboard.press("Escape")
      assert.equal(await owners.getAttribute("aria-expanded"), "false")
      await board(page)
      const picker = $("#demo-periodpicker")
      const period = picker.locator("p[role=status]").first()
      const original = await period.innerText()
      assert.match(original, /[\u0600-\u06ff].*2024-02-29/)
      const steps = period.locator("xpath=preceding-sibling::div[1]").getByRole("button")
      await steps.last().tap()
      assert.notEqual(await period.innerText(), original)
      await steps.first().press("Enter")
      assert.equal(await period.innerText(), original)
      const panel = $("#demo-editablepanel")
      const edit = $("#demo-editablepanel-trigger")
      await edit.tap()
      const memo = panel.getByRole("textbox")
      const previous = await memo.inputValue()
      await memo.fill("discarded")
      await $("#demo-editablepanel-cancel").tap()
      await $("#demo-editablepanel-discard").press("Enter")
      assert.ok(await edit.evaluate(el => el === document.activeElement), "Cancel restores focus")
      await edit.press("Enter")
      assert.equal(await memo.inputValue(), previous)
      await memo.fill("saved memo")
      await $("#demo-editablepanel-save").tap()
      await panel.getByText("saved memo", { exact: true }).waitFor()
      const trigger = $("#demo-treeselect")
      await trigger.tap()
      await $("#demo-treeselect-panel").waitFor()
      await page.keyboard.press("Escape")
      await $("#demo-treeselect-panel").waitFor({state:"hidden"})
    } else {
      const swatches = await $("#demo-sharebar li [data-series], #demo-sharebar li [aria-hidden='true'] > *").evaluateAll(els => els.map(el => { const r = el.getBoundingClientRect(); return Math.min(r.width, r.height) }))
      assert.ok(swatches.length >= 4 && swatches.every(size => size >= 4), `the ShareBar legend swatches are ${swatches}`)
      for (const id of ["bar", "pie", "combo", "waterfall", "sankey"]) {
        const plot = $("#demo-" + id + "-plot")
        const events = $("#clear-" + id).locator("xpath=../..").locator("pre")
        const activations = async () => (await events.innerText()).match(/OnActivate\(/g)?.length ?? 0
        await plot.tap()
        assert.equal(await activations(), 1, id + " tap")
        await plot.press("Home")
        await plot.press("ArrowRight")
        assert.equal(await activations(), 1, id + " inspection")
        await plot.press("Enter")
        assert.equal(await activations(), 2, id + " keyboard activation")
        assert.ok(await plot.evaluate(el => el === document.activeElement))
      }
      const table = $("#demo-sankey-table")
      assert.equal(await table.locator("tbody tr").count(), 4)
      await $("#demo-sankey-show").tap()
      await $("#demo-sankey-activate-0-2").press("Enter")
      const log = $("#clear-sankey").locator("xpath=../..").locator("pre")
      assert.match(await log.innerText(), /OnActivate\(income, needs\)/)
      await $("#param-sankey-links").getByText("simple", { exact: true }).tap()
      assert.equal(await table.locator("tbody tr").count(), 1)
    }
    console.log("Touch passed", path)
  }
  await page.close()
}

async function checkAccessibility(page, name, selector) {
  const failures = await page.evaluate(async selector => {
    const result = await axe.run(selector || document, {
      preload: false, runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa"] },
    })
    return result.violations.map(v => [v.id, v.nodes.length, v.nodes[0].target, v.nodes[0].failureSummary])
  }, selector)
  assert.deepEqual(failures, [], name + " accessibility")
}

async function accessibility() {
  // Axe injects its own styles. Only this isolated audit context permits them.
  const page = await browser.newPage({ baseURL, bypassCSP: true, viewport: { width: 375, height: 900 } })
  await page.addInitScript({ path: require.resolve("axe-core/axe.min.js") })
  for (const path of routes) {
    await open(page, path)
    await checkAccessibility(page, path)
    if (path === "/widgets") {
      // The initial mapping step has no error. Review exposes invalid cells
      // on an alternate surface that the first scan cannot see.
      await page.emulateMedia({ reducedMotion: "reduce" })
      const wizard = page.locator("#demo-importwizard")
      await wizard.getByRole("button", { name: "Continue", exact: true }).click()
      await wizard.locator('tbody input[aria-invalid="true"]').waitFor()
      const themes = new Set()
      for (let i = 0; i < 3; i++) {
        const theme = await page.locator("[data-page]").getAttribute("data-theme")
        themes.add(theme)
        await checkAccessibility(page, "Import review " + theme, "#demo-importwizard")
        await page.locator("#mode-toggle").click()
      }
      assert.equal(themes.size, 3)
      await page.emulateMedia({ reducedMotion: "no-preference" })
    }
    console.log("Axe passed", path)
  }
  await page.close()
}

// Without scripts only the server's answer shows, which is the first paint.
async function firstPaint() {
  for (const mode of ["dark", "contrast", "light"]) {
    const context = await browser.newContext({ baseURL, javaScriptEnabled: false, colorScheme: mode === "light" ? "dark" : "light" })
    await context.addCookies([{ name: "gwfw-mode", value: mode, url: baseURL }])
    const page = await context.newPage()
    const response = await page.goto("/controls")
    assert.match(response.headers().vary, /Cookie/i)
    const root = page.locator("[data-page]")
    assert.equal(await root.getAttribute("data-theme"), mode)
    const paint = locator => locator.evaluate(el => [getComputedStyle(el).backgroundColor, getComputedStyle(el).colorScheme])
    const [canvas, own] = [await paint(page.locator("html")), await paint(root)]
    assert.deepEqual(canvas, own, "the canvas does not match the " + mode + " page")
    assert.equal(own[1], mode === "light" ? "light" : "dark")
    await context.close()
  }
  const context = await browser.newContext({ baseURL })
  const page = await context.newPage()
  await open(page, "/controls")
  for (let i = 0; i < 3; i++) {
    await page.locator("#mode-toggle").click()
    const chosen = await page.locator("[data-page]").getAttribute("data-theme")
    const cookie = (await context.cookies()).find(c => c.name === "gwfw-mode")
    assert.equal(cookie?.value, chosen)
    assert.equal(cookie.sameSite, "Lax")
  }
  await context.close()
  console.log("First paint passed")
}

try {
  await ready()
  await firstPaint()
  const page = await browser.newPage({ baseURL, reducedMotion: "reduce" })
  page.setDefaultTimeout(15000)
  page.on("pageerror", error => errors.push(error.message))
  page.on("console", message => {
    if (["warning", "error"].includes(message.type())) errors.push(message.text())
  })
  page.on("response", response => {
    if (response.status() >= 400) errors.push(response.status() + " " + response.url())
  })
  await open(page, "/controls")
  await interactionMotion(page)
  await page.emulateMedia({ reducedMotion: "no-preference" })
  await open(page, "/widgets")
  await widgetMotion(page)
  await open(page, "/charts")
  // The entrances of a page from the server can end before the charts are mounted.
  await page.waitForFunction(() => ![...document.querySelectorAll("g[data-enter]")].some(g => g.checkVisibility()))
  await chartMotion(page)
  await page.emulateMedia({ reducedMotion: "reduce" })
  await interactions(page)
  await layoutRecipes(page)
  console.log("Interactions passed")
  await page.emulateMedia({ reducedMotion: "no-preference" })
  await layouts(page)
  assert.deepEqual(errors, [], "Unexpected console or network errors")
  await page.close()
  await touchExamples()
  assert.deepEqual(errors, [], "Unexpected touch errors")
  await accessibility()
} finally {
  server?.kill()
  await browser.close()
}
