import assert from "node:assert/strict"

// Exercise actual control state changes before the form tests. Each lab's
// structural settings are reset afterwards, so those tests start clean.
export async function interactionMotion(page) {
  const choose = (id, key, name) => page.locator("#param-" + id + "-" + key)
    .getByRole("button", {name, exact: true}).click()
  const disclosure = page.locator("#lab-disclosure")
  await page.emulateMedia({ reducedMotion: "no-preference" })

  // Native details can report open immediately while the content stays at
  // zero height. Record the intermediate rendered heights in both directions.
  for (const mount of ["eager", "lazy-once", "dispose-on-close"]) {
    await choose("disclosure", "mount", mount)
    await choose("disclosure", "motionSpeed", "slow")
    const trace = await disclosure.evaluate(async el => {
      const summary = el.querySelector("summary")
      const frame = () => new Promise(requestAnimationFrame)
      const heights = []
      for (let i = 0; i < 2; i++) {
        const start = el.offsetHeight
        summary.click()
        const samples = []
        const until = performance.now() + 420
        do {
          await frame()
          samples.push(el.offsetHeight)
        } while (performance.now() < until)
        const end = el.offsetHeight
        heights.push([start, end, samples.some(h => h > Math.min(start,end) && h < Math.max(start,end))])
      }
      return { heights, retained: !!el.lastElementChild.textContent }
    })
    const [[closed, open, opening], [before, after, closing]] = trace.heights
    assert.ok(open > closed && before === open && after === closed && opening && closing, mount + JSON.stringify(trace))
    assert.equal(trace.retained, mount !== "dispose-on-close", mount)
  }
  await choose("disclosure", "mount", "eager")
  await choose("disclosure", "motionSpeed", "Default")
  await choose("disclosure", "motion", "none")
  const summary = disclosure.locator("summary")
  await summary.press("Enter")
  assert.equal(await disclosure.evaluate(el => el.open && el.offsetHeight > el.firstElementChild.offsetHeight + 5), true)
  await summary.press("Space")
  assert.equal(await disclosure.evaluate(el => !el.open && document.activeElement === el.firstElementChild), true)
  await choose("disclosure", "motion", "Default")

  // An action must animate a visible part of the control, never the lab
  // setting button or an unrelated animation that was already running.
  for (const selector of [
    "#lab-checkbox", "#lab-switch", "#lab-radio input:not(:checked):enabled",
    "#lab-segmented button[aria-pressed=false]:enabled", "#lab-toggle button[aria-pressed=false]:enabled",
    "#lab-chip-toggle", "#lab-rating-5", "#lab-checkgroup input:not(:checked):enabled",
  ]) {
    const animated = await page.locator(selector).first().evaluate(el => {
      const lab = el.closest("section")
      const effects = () => lab.getAnimations({subtree:true}).filter(a => a.constructor.name === "Animation")
      const previous = effects()
      el.click()
      return effects().some(a => {
        const box = a.effect.target.getBoundingClientRect()
        return !previous.includes(a) && box.width > 0 && box.height > 0
      })
    })
    assert.ok(animated, selector + " state feedback")
  }
  await choose("button", "motion", "rise")
  const labelMoves = await page.locator("#lab-button").evaluate(button => {
    button.click()
    return button.getAnimations({subtree:true}).some(a =>
      a.constructor.name === "Animation" && a.effect.target !== button && a.effect.target.textContent)
  })
  assert.ok(labelMoves, "Button activation moves its label")
  await choose("button", "motion", "Default")
  await choose("money", "motion", "rise")
  const live = await page.locator("#param-money-minor").getByRole("button", {name:"0", exact:true}).evaluate(button => {
    const amount = button.closest("section").querySelector("[data-motion=rise]")
    const previous = amount.getAnimations()
    const before = amount.textContent
    button.click()
    const change = amount.getAnimations().find(a => !previous.includes(a))
    return [amount.isConnected, amount.textContent !== before, !!change]
  })
  assert.deepEqual(live, [true,true,true], "Money updates in place")
  await page.emulateMedia({ reducedMotion: "reduce" })
  await page.waitForFunction(() => !document.querySelector("[data-motion=rise]").getAnimations().length)
  await choose("money", "minor", "543210")
  assert.equal(await page.locator("[data-motion=rise]").evaluate(el => el.getAnimations().length), 0)
}

// Entering a plot by keyboard should reveal its own active mark. No motion is
// attached to individual data points, including on charts with large series.
export async function chartMotion(page) {
  const checked = await page.evaluate(async () => {
    const plots = document.querySelectorAll('figure [id$="-plot"][tabindex="0"]')
    const missing = []
    for (const plot of plots) {
      plot.focus({preventScroll:true})
      await new Promise(requestAnimationFrame)
      const active = plot.querySelector('g[data-on="true"]')
      if (!active?.getAnimations().length || !active.getBoundingClientRect().width) missing.push(plot.id)
      plot.blur()
    }
    return [plots.length, missing]
  })
  assert.deepEqual(checked, [17, []], "interactive chart overlays")
}

export async function widgetMotion(page) {
  const results = await page.evaluate(async () => {
    const missing = []
    const actions = {
      accordion: 'button[aria-expanded="false"]', panel: 'button[aria-expanded="false"]',
      tree: '[role=treeitem][aria-expanded=false] [data-point]', tabs: "#demo-tabs-limits",
      stepper: "button:nth-child(2)", carousel: 'button[aria-label*=Next]',
      pagination: 'button[aria-label*=" 2"]', datagrid: "button", table: "button",
    }
    for (const [name, selector] of Object.entries(actions)) {
      const root = document.getElementById("demo-" + name)
      const runs = () => root.getAnimations({subtree:true}).filter(a => a.constructor.name === "Animation")
      const previous = runs()
      root.querySelector(selector).click()
      // A busy grid may commit and finish the effect before the next
      // paint. Capture the animation object as soon as it is registered.
      let added = runs().filter(a => !previous.includes(a))
      if (!added.length) {
        await new Promise(requestAnimationFrame)
        added = runs().filter(a => !previous.includes(a))
      }
      if (!added.length) missing.push(name)
      if (["accordion","tree","panel"].includes(name)) {
        const opening = added.find(a => a.effect.getKeyframes()[0].gridTemplateRows === "0fr")
        if (!opening) {
          missing.push(name + " expansion")
          continue
        }
        opening.pause()
        const target = opening.effect.target
        opening.currentTime = opening.effect.getTiming().duration / 4
        const mid = target.getBoundingClientRect().height
        opening.finish()
        if (!(mid > 0 && mid < target.getBoundingClientRect().height)) missing.push(name + " height")
      }
    }
    return missing
  })
  assert.deepEqual(results, [], "widget state changes")

  // Composed controls must pass the selected direction to their moving parts
  // without replaying a second entrance on a nested button or search field.
  for (const id of ["toolbar", "treeselect", "splitbutton"]) {
    await page.locator("#param-" + id + "-motion").getByRole("button", {name:"rise", exact:true}).click()
    const moved = await page.locator("#demo-" + id).evaluate(async (root, id) => {
      const lab = root.closest("section")
      const effects = () => lab.getAnimations({subtree:true}).filter(a => a.constructor.name === "Animation")
      const click = async (item, target) => {
        const previous = effects()
        item.click()
        const matches = () => effects().some(a => {
          if (previous.includes(a) || !a.effect.target.matches(target)) return false
          const first = a.effect.getKeyframes()[0]
          return /^translateY\([1-9]/.test(first.transform) || /^0px [1-9]/.test(first.translate)
        })
        if (!matches()) await new Promise(requestAnimationFrame)
        return matches()
      }
      if (id === "toolbar") return click(root.querySelector("button[aria-pressed]"), "button[aria-pressed]")
      if (id === "splitbutton") return click(root.querySelector("button[aria-haspopup]"), '[role="menu"]')
      if (!await click(root, "#demo-treeselect-panel")) return false
      if (lab.querySelectorAll("[data-motion]").length !== 1 || lab.querySelectorAll("#demo-treeselect").length !== 1) return false
      const expanded = await click(lab.querySelector('[role="tree"] button[aria-expanded=false]'), "button[aria-expanded=true]")
      const selected = await click(lab.querySelector('[role="treeitem"][aria-checked=true]'), "#demo-treeselect")
      root.click()
      return expanded && selected
    }, id)
    assert.ok(moved, id + " inherits the selected motion")
  }
}
