// Checks in Chromium that the range inputs of the kit are filled with the colour of the
// primary button and never with the signal colour, in each colour mode, with the stock
// red signal, another signal and a brand-coloured button, and that the painted fill stands out from the page
// and from the rest of the track by 3:1. SHOTS=<directory> keeps a picture of each page.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { once } from "node:events"
import { createServer } from "node:http"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { chromium } from "playwright"

const dir = await mkdtemp(join(tmpdir(), "widget-slideraccent-"))
const goRoot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim()
const wasm = join(dir, "app.wasm")
execFileSync("go", ["build", "-tags", "fwdev", "-o", wasm, "./slideraccent"], { env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit" })
const files = {
  "/app.wasm": ["application/wasm", await readFile(wasm)],
  "/exec.js": ["text/javascript", await readFile(join(goRoot, "lib", "wasm", "wasm_exec.js"))],
}
const index = '<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Slider accent</title><div id="app"></div><script src="/exec.js"></script>' +
  '<script>const go = new Go(); WebAssembly.instantiateStreaming(fetch("/app.wasm"), go.importObject).then(r => go.run(r.instance))</script>'
const server = createServer((req, res) => {
  const [type, body] = files[new URL(req.url, "http://127.0.0.1").pathname] || ["text/html", index]
  res.writeHead(200, { "Content-Type": type })
  res.end(body)
})
const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
const errors = []

const luminance = rgb => {
  const [r, g, b] = rgb.map(v => v / 255).map(v => v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
const contrast = (a, b) => {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y)
  return (high + 0.05) / (low + 0.05)
}
const parse = colour => colour.match(/[\d.]+/g).slice(0, 3).map(Number)
const near = (a, b) => a.every((v, i) => Math.abs(v - b[i]) <= 3)

try {
  server.listen(0, "127.0.0.1")
  await once(server, "listening")
  const page = await browser.newPage({ reducedMotion: "reduce", viewport: { width: 480, height: 900 } })
  page.on("pageerror", e => errors.push(e.message))
  page.on("console", msg => { if (msg.type() === "error" || /gowebframewidgets:/.test(msg.text())) errors.push(msg.text()) })

  // painted reads the pixels of an input along the middle of its track, at shares of its
  // length from the filled end.
  const painted = async (id, vertical, shares) => {
    const shot = (await page.locator("#" + id).screenshot()).toString("base64")
    return page.evaluate(async ({ shot, vertical, shares }) => {
      const bytes = Uint8Array.from(atob(shot), c => c.charCodeAt(0))
      const picture = await createImageBitmap(new Blob([bytes], { type: "image/png" }))
      const canvas = new OffscreenCanvas(picture.width, picture.height), pen = canvas.getContext("2d")
      pen.drawImage(picture, 0, 0)
      return shares.map(share => {
        const x = vertical ? picture.width / 2 : picture.width * share
        const y = vertical ? picture.height * (1 - share) : picture.height / 2
        return [...pen.getImageData(Math.floor(x), Math.floor(y), 1, 1).data].slice(0, 3)
      })
    }, { shot, vertical, shares })
  }

  for (const mode of ["light", "dark", "contrast"]) {
    for (const theme of ["stock", "signal", "brand"]) {
      const at = `${mode}, ${theme}`
      await page.goto(`http://127.0.0.1:${server.address().port}/?${mode}-${theme}#/${mode}/${theme}`)
      await page.waitForFunction(() => window.__FW_WASM_READY__)
      await page.locator("#primary").waitFor()
      const [button, ground, check] = (await page.evaluate(() => [
        getComputedStyle(document.getElementById("primary")).backgroundColor,
        getComputedStyle(document.querySelector("main")).backgroundColor,
        getComputedStyle(document.querySelector('#check [data-state="true"], #check[data-state="true"]')).backgroundColor,
      ])).map(parse)
      if (process.env.SHOTS) await page.screenshot({ path: join(process.env.SHOTS, `slideraccent-${mode}-${theme}.png`) })
      if (theme !== "brand") assert.deepEqual(button, check, `${at}: the button and a checked box differ`)
      for (const id of ["slider", "vertical", "range-low", "range-high", "colour-alpha"]) {
        // The fill, the thumb (the values are 50, or 80 for the upper one) and the empty track.
        const value = id === "range-high" ? 0.79 : 0.5
        const [fill, thumb, rest] = await painted(id, id === "vertical", [0.25, value, 0.93])
        if (process.env.SHOTS) console.log(at, id, { fill, thumb, rest }, contrast(fill, ground).toFixed(2), contrast(fill, rest).toFixed(2))
        assert.ok(near(fill, button), `${at}: the track of ${id} is ${fill}, want the button's ${button}`)
        assert.ok(near(thumb, button), `${at}: the thumb of ${id} is ${thumb}, want the button's ${button}`)
        assert.ok(contrast(fill, ground) >= 3, `${at}: ${id} on the page is ${contrast(fill, ground).toFixed(2)}:1, want 3:1`)
        assert.ok(contrast(fill, rest) >= 3, `${at}: ${id} on its empty track is ${contrast(fill, rest).toFixed(2)}:1, want 3:1`)
      }
      const [bar, barRest] = (await page.evaluate(() => {
        const track = document.querySelector('#range [aria-hidden="true"]')
        return [getComputedStyle(track.firstElementChild).backgroundColor, getComputedStyle(track).backgroundColor]
      })).map(parse)
      assert.deepEqual(bar, button, `${at}: the bar between the two values is not the button's colour`)
      assert.ok(contrast(bar, barRest) >= 3, `${at}: the bar on its track is ${contrast(bar, barRest).toFixed(2)}:1, want 3:1`)
    }
  }
  assert.deepEqual(errors, [], "browser errors")
  console.log("Slider accent checks passed")
} finally {
  server.closeAllConnections()
  server.close()
  await browser.close()
  await rm(dir, { recursive: true, force: true })
}
