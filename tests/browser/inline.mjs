import assert from "node:assert/strict"

// Ask Chromium for the computed name and description, including references
// to hidden nodes. DOM text alone cannot prove what a link exposes.
async function accessibleNode(page, selector) {
  const session = await page.context().newCDPSession(page)
  try {
    const { root } = await session.send("DOM.getDocument")
    const { nodeId } = await session.send("DOM.querySelector", { nodeId: root.nodeId, selector })
    const { nodes } = await session.send("Accessibility.getPartialAXTree", { nodeId, fetchRelatives: false })
    assert.equal(nodes[0].ignored, false)
    return nodes[0]
  } finally {
    await session.detach()
  }
}

export async function inlineControls(page, rtl = false) {
  const $ = selector => page.locator(selector)
  const kbd = $("#lab-kbd")
  assert.equal(await kbd.ariaSnapshot(), "- text: Control K")
  const label = rtl ? "\u062a\u062d\u0643\u0645 \u0648\u0632\u0627\u0626\u062f" : "Control plus"
  await $("#param-kbd-keys").fill("Ctrl++")
  await $("#param-kbd-label").fill(label)
  await $("#param-kbd-sequence").fill("Meta+P")
  await $("#param-kbd-platform").getByRole("button", { name: "mac", exact: true }).press("Enter")
  assert.deepEqual(await kbd.locator("kbd").allTextContents(), ["\u2303", "+", "\u2318", "P"])
  assert.equal(await kbd.ariaSnapshot(), "- text: " + label + ", Meta+P")
  assert.equal(await kbd.evaluate(el => el.tabIndex), -1)
  await $("#param-kbd-description").fill("Zoom")
  await $("#param-kbd-ariaLabel").fill("Shortcut")
  const group = await accessibleNode(page, "#lab-kbd")
  assert.equal(group.name.value, "Shortcut")
  assert.equal(group.description.value, "Zoom")
  assert.equal(await kbd.ariaSnapshot(), '- group "Shortcut"')
  if (rtl) {
    await $("#param-kbd-platform").getByRole("button", { name: "windows", exact: true }).press("Enter")
    await $("#param-kbd-sequence").fill("Control+Shift+Option+Meta+PageDown")
    assert.ok(await kbd.evaluate(el => {
      const [a, b] = el.querySelectorAll(":scope > span[aria-hidden]")
      const keys = a.querySelectorAll("kbd")
      return keys[0].getBoundingClientRect().left < keys[1].getBoundingClientRect().left &&
        b.getBoundingClientRect().top > a.getBoundingClientRect().top && el.scrollWidth <= el.clientWidth
    }), "chords wrap in RTL without reversing the keys")
  }

  const target = $("#param-link-target")
  await target.getByRole("button", { name: "blank", exact: true }).press("Enter")
  await $("#param-link-rel").getByRole("button", { name: "nofollow" }).press("Enter")
  const link = $("#lab-link")
  assert.equal(await link.getAttribute("rel"), "noopener noreferrer nofollow")
  const hint = rtl ? "\u064a\u0641\u062a\u062d \u0641\u064a \u0639\u0644\u0627\u0645\u0629 \u062a\u0628\u0648\u064a\u0628 \u062c\u062f\u064a\u062f\u0629" : "opens in a new tab"
  assert.equal((await accessibleNode(page, "#lab-link")).name.value, "Read the calibration guide (" + hint + ")")
  await $("#param-link-description").fill("Guide")
  await $("#param-link-ariaLabel").fill("Manual")
  const named = await accessibleNode(page, "#lab-link")
  assert.equal(named.name.value, "Manual")
  assert.equal(named.description.value, "Guide " + hint)
  await target.getByRole("button", { name: "parent" }).press("Enter")
  assert.equal((await accessibleNode(page, "#lab-link")).description.value, "Guide")
  await target.getByRole("button", { name: "blank", exact: true }).press("Enter")
  await $("#param-link-disabled").press("Space")
  assert.equal((await accessibleNode(page, "#lab-link")).description.value, "Guide")
  assert.equal(await link.getAttribute("href"), null)
  assert.equal(await link.getAttribute("aria-disabled"), "true")
}
