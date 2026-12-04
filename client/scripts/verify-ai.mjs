import { chromium } from 'playwright-core'
import assert from "node:assert/strict";

const chrome = process.env.CHROME_PATH || 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
const base = process.env.APP_URL || 'http://localhost:5173'

const browser = await chromium.launch({
  executablePath: chrome,
  headless: true,
  args: ["--enable-unsafe-swiftshader", "--use-angle=swiftshader", "--no-sandbox"],
})
const page = await browser.newPage({ viewport: { width: 1440, height: 1000 } })
const result = {}

async function waitForAnswer(dialog) {
  await dialog.evaluate((element) => new Promise((resolve, reject) => {
    if (element.dataset.streaming === 'false') {
      resolve()
      return
    }
    const timeout = setTimeout(() => {
      observer.disconnect()
      reject(new Error('answer did not finish within 90s'))
    }, 90000)
    const observer = new MutationObserver(() => {
      if (element.dataset.streaming === 'false') {
        clearTimeout(timeout)
        observer.disconnect()
        resolve()
      }
    })
    observer.observe(element, { attributes: true, attributeFilter: ['data-streaming'] })
  }))
}

try {
  await page.goto(base + '/', { waitUntil: 'networkidle' })
  const homeTitle = await page.title()

  await page.getByRole('button', { name: '打开织语 AI 导览' }).click()
  const dialog = page.getByRole('dialog', { name: '织语 AI 导览' })
  await dialog.waitFor({ state: 'visible' })
  await dialog.getByRole('button', { name: /苗族百褶裙/ }).click()
  await waitForAnswer(dialog)
  await dialog.getByRole('button', { name: /来源\s*\d+/ }).waitFor({ state: 'visible', timeout: 30000 })

  result.home = {
    title: homeTitle,
    citationChips: await dialog.locator('[data-cite]').count(),
    sourceButton: await dialog.getByRole('button', { name: /来源\s*\d+/ }).first().innerText(),
    excerpt: (await dialog.innerText()).slice(0, 500),
  }

  await dialog.getByRole('button', { name: /来源\s*\d+/ }).first().click()
  const sources = page.getByRole("dialog", { name: "回答来源" });
  await sources.waitFor();
  result.sources = {
    drawerOpen: true,
    locatableHotspots: await sources.getByRole("button", { name: "在模型上查看" }).count(),
  }
  await page.getByRole('button', { name: '关闭来源' }).click()

  const catalogResponse = await page.request.get(base + '/api/garments?page=1&limit=100')
  const catalog = await catalogResponse.json()
  if (!catalogResponse.ok() || catalog.code !== 0 || !Array.isArray(catalog.data?.items)) {
    throw new Error('Unable to load the collection for 3D verification')
  }
  let target
  let targetAnnotation
  for (const garment of catalog.data.items) {
    if (!garment.model_id && !garment.model_url) continue
    const response = await page.request.get(`${base}/api/garments/${garment.id}/annotations`)
    const annotations = await response.json()
    if (response.ok() && annotations.code === 0 && annotations.data?.length) {
      target = garment
      targetAnnotation = annotations.data[0]
      break
    }
  }
  if (!target || !targetAnnotation) throw new Error('No garment with a model and annotations is available')
  await page.goto(`${base}/detail/${target.id}`, { waitUntil: 'networkidle' })
  await page.getByRole('button', { name: '问织语' }).click()
  const detailDialog = page.getByRole('dialog', { name: '织语 AI 导览' })
  await detailDialog.waitFor({ state: 'visible' })
  await detailDialog.getByRole('textbox', { name: '输入你的问题' }).fill(`请解释「${targetAnnotation.title}」，并在 3D 中指出这个细节。`)
  await detailDialog.getByRole('button', { name: '发送', exact: true }).click()
  await waitForAnswer(detailDialog)

  const action = detailDialog.getByRole('button', { name: /在 3D 中查看/ })
  await action.waitFor({ state: 'visible', timeout: 30000 })
  const actionLabel = await action.innerText()
  const annotationTitle = actionLabel.match(/「(.+?)」/)?.[1]
  const selectedHotspot = page.getByRole("button", { name: annotationTitle, exact: true, pressed: true });
  assert.equal(await selectedHotspot.count(), 0);
  await action.click()
  if (annotationTitle) {
    await selectedHotspot.waitFor();
  }
  const panelBox = await detailDialog.boundingBox();
  const viewerBox = await page.locator(".viewport-3d").boundingBox();
  assert.ok(panelBox && viewerBox && panelBox.x >= viewerBox.x + viewerBox.width, "Desktop panel should sit beside the model");

  result.detail = {
    actionLabel,
    annotationTitle,
    annotationCardVisible: annotationTitle
      ? await selectedHotspot.isVisible()
      : false,
    url: page.url(),
  }
  result.mobile = [];
  for (const width of [320, 390]) {
    const mobile = await browser.newPage({ viewport: { width, height: 844 }, isMobile: true });
    await mobile.goto(base + "/", { waitUntil: "domcontentloaded" });
    await mobile.getByRole("button", { name: "打开织语 AI 导览" }).press("Enter");
    const mobileDialog = mobile.getByRole("dialog", { name: "织语 AI 导览" });
    await mobileDialog.waitFor();
    const box = await mobileDialog.boundingBox();
    assert.ok(box && box.height < 844 * 0.75 && box.y > 0, "Mobile chat should leave part of the page visible");
    await mobile.keyboard.press("Escape");
    await mobileDialog.waitFor({ state: "hidden" });
    result.mobile.push({ width, panelHeight: box.height, closedByEscape: true });
    await mobile.close();
  }

  console.log(JSON.stringify({ ok: true, result }, null, 2))
} catch (error) {
  try {
    result.failureText = (await page.getByRole("dialog").first().innerText({ timeout: 1000 })).slice(0, 1200);
  } catch {}
  console.error(JSON.stringify({ ok: false, error: String(error), result }, null, 2))
  process.exitCode = 1
} finally {
  await browser.close()
}
