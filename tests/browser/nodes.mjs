import assert from "node:assert/strict"

// The caller opens /widgets with a hydrated Arabic RTL, contrast, reduced-motion
// page at 375 CSS pixels and enables Playwright's touch input.
export async function nodes(page) {
  const editor = page.locator("#demo-nodeeditor")
  await editor.waitFor()
  await page.waitForFunction(() => document.documentElement.getAttribute("dir") === "rtl")
  assert.equal(await page.locator("[data-shell]").getAttribute("data-theme"), "contrast")
  assert.equal(await page.evaluate(() => matchMedia("(prefers-reduced-motion: reduce)").matches), true)
  assert.equal((await page.evaluate(() => innerWidth)), 375)

  const graph = editor.locator("[aria-label='العقد']")
  const source = graph.locator('[data-node="source"]')
  const output = graph.locator('[data-node="output"]')
  const format = graph.locator('[data-node="format"]')
  const port = (node, key) => node.locator(`[data-port="${key}"]`)
  const status = editor.locator('[role="status"]')

  // Keyboard activation selects an output, then tries an incompatible input.
  await port(format, "format/text").focus()
  await page.keyboard.press("Enter")
  await port(output, "output/value").focus()
  await page.keyboard.press("Enter")
  assert.match(await status.innerText(), /تعذر/)
  assert.equal(await editor.locator("[data-edge]").count(), 0)

  // Compatible ports connect without dragging, and the inspector names the edge.
  await port(source, "source/value").focus()
  await page.keyboard.press("Enter")
  assert.match(await status.innerText(), /اختر منفذ إدخال/)
  await port(format, "format/amount").focus()
  await page.keyboard.press("Enter")
  assert.match(await status.innerText(), /تم إنشاء الاتصال/)
  const inspector = editor.getByRole("region", {name:"فاحص الاتصالات"})
  const edge = inspector.getByRole("listitem").filter({hasText:"Monthly total"})
  await edge.waitFor()
  assert.match(await edge.innerText(), /Format amount/)

  // Move the source by its non-pointer control, select the output, then undo.
  const sourceMove = source.getByRole("button", {name:/Monthly total .*يمين/})
  await sourceMove.focus()
  await page.keyboard.press("Enter")
  assert.equal(await source.evaluate(el => getComputedStyle(el).getPropertyValue("--w-ne-col").trim()), "3")
  const outputSelect = output.getByRole("button", {name:"Preview", exact:true})
  await outputSelect.focus()
  await page.keyboard.press("Enter")
  assert.equal(await outputSelect.getAttribute("aria-pressed"), "true")
  await inspector.getByText("Synthetic preview: $1,240", {exact:true}).waitFor()
  const undo = editor.getByRole("button", {name:"تراجع عن تغيير الرسم البياني"})
  await undo.focus()
  await page.keyboard.press("Enter")
  assert.equal(await source.evaluate(el => getComputedStyle(el).getPropertyValue("--w-ne-col").trim()), "2")
  assert.equal(await editor.locator("[data-edge]").count(), 1)

  // Touch activation is also available; the structured connection list removes
  // an edge without requiring a pointer gesture on the graph.
  const remove = edge.getByRole("button", {name:/إزالة الاتصال/})
  await remove.tap()
  await edge.waitFor({state:"detached"})
  assert.equal(await editor.locator("[data-edge]").count(), 0)

  const generated = page.locator("#widget-nodeeditor pre").filter({hasText:"widgets.NodeEditor(ctx"}).first()
  const code = await generated.innerText()
  for (const label of ["Monthly total", "Preview", "Format amount", "Formatted text"]) {
    assert.ok(code.includes(label), `generated code omits live node content: ${label}`)
  }
  assert.ok(code.includes("Edges: nil"), "generated code should match the edge free live fixture")
}
