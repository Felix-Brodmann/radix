import { expect, test } from '@playwright/test'

test('Startseite lädt und der Projektstand ist per Tastatur erreichbar', async ({ page }, testInfo) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))

  const response = await page.goto('/')
  expect(response?.ok()).toBe(true)
  await expect(page.getByRole('heading', { level: 1, name: 'Ahnenforschung' })).toBeVisible()
  await expect(page.locator('html')).toHaveAttribute('lang', 'de')
  await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(248, 247, 242)')
  const { scrollWidth, clientWidth } = await page.evaluate(() => ({
    scrollWidth: document.documentElement.scrollWidth,
    clientWidth: document.documentElement.clientWidth,
  }))
  expect(scrollWidth).toBeLessThanOrEqual(clientWidth)
  await page.screenshot({ path: testInfo.outputPath('startseite.png') })

  await page.keyboard.press('Tab')
  const statusLink = page.getByRole('link', { name: 'Projektstand ansehen' })
  await expect(statusLink).toBeFocused()
  await expect(statusLink).toHaveCSS('outline-style', 'solid')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL('/projektstand')
  await page.reload()
  await expect(page.getByRole('heading', { level: 1, name: 'Projektstand' })).toBeVisible()
  await page.getByRole('link', { name: 'Zur Startseite' }).click()
  await expect(page).toHaveURL('/')
  expect(errors).toEqual([])
})
