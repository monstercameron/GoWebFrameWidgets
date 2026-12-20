import assert from "node:assert/strict"

// Run in the Arabic, high-contrast, reduced-motion touch context.
export async function board(page) {
  const root = page.locator("#demo-board")
  const handle = lane => root.locator("#demo-board-" + lane + "-0-move")
  const undo = page.locator("#demo-board-undo")
  const focused = async target => {
    await target.waitFor()
    assert.equal(await target.evaluate(el => document.activeElement === el), true, "focus follows the card")
    assert.equal(await target.getAttribute("aria-pressed"), "false")
    assert.equal(await root.locator("[data-moving=true]").count(), 0)
  }
  await page.locator("#param-board-rtl").press("Space")
  const todo = handle("todo")
  await todo.tap()
  await todo.press("Space")
  await todo.press("ArrowDown")
  assert.equal(await root.locator("[data-moving=true]").count(), 1)
  await todo.press("Escape")
  await focused(todo)
  assert.ok(await undo.isDisabled())

  const doing = handle("doing")
  const done = handle("done")
  const name = await doing.getAttribute("aria-label")
  await doing.press("Space")
  await doing.press("ArrowLeft")
  await doing.press("Enter")
  await focused(done)
  assert.equal(await doing.count(), 0)
  assert.equal(await done.getAttribute("aria-label"), name)
  assert.match(await root.getByRole("status").textContent(), /\u0645\u0643\u062a\u0645\u0644.*[1\u0661].*[1\u0661]/)
  await undo.tap()
  await focused(doing)
  assert.equal(await done.count(), 0)
  assert.ok(await undo.isDisabled())

  // Cross the handle boundary with a real mouse pointer, then drop into
  // the empty list. Pointer capture must keep routing movement to the handle.
  await doing.evaluate(el => el.scrollIntoView({ block: "center" }))
  const source = await doing.boundingBox()
  const targetList = await root.getByRole("list").last().boundingBox()
  await page.mouse.move(source.x + source.width / 2, source.y + source.height / 2)
  await page.mouse.down()
  await page.mouse.move(targetList.x + targetList.width / 2, targetList.y + targetList.height / 2, { steps: 8 })
  await page.mouse.up()
  await focused(done)
  await undo.tap()
  await focused(doing)

  const menu = target => target.locator("..").getByRole("button", { name: /\u0646\u0642\u0644 \u0625\u0644\u0649/ })
  await menu(doing).tap()
  await page.getByRole("menuitem", { name: "\u0645\u0643\u062a\u0645\u0644", exact: true }).tap()
  await focused(done)
  await menu(done).tap()
  assert.ok(await page.getByRole("menuitem", { name: "\u0627\u0644\u0645\u0647\u0627\u0645 \u0627\u0644\u0645\u0642\u0628\u0644\u0629" }).isDisabled())
  await page.keyboard.press("Escape")
  await page.locator("#param-board-grouping").getByRole("button", { name: "priority" }).tap()
  const high = handle("high")
  await focused(high)
  assert.equal(await high.getAttribute("aria-label"), name)
  assert.equal(await root.evaluate(el => el.scrollWidth <= el.clientWidth), true, "narrow board fits")
}
