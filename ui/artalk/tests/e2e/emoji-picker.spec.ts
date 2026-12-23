import { expect, test } from '@playwright/test'

// Many groups make the bottom category switcher wider than a phone screen,
// which is the layout exercise for issue #989.
const groups = ['猫猫虫', 'Cat', 'Heo', '派蒙', '蒙德', '璃月', '稻妻', '须弥', '枫丹', '至冬']

const emoticons = groups.map((name) => ({
  name,
  type: 'emoji' as const,
  items: Array.from({ length: 8 }, (_, i) => ({ key: `${name} ${i + 1}`, val: '😀' })),
}))

/** Tabs whose rendered box falls outside the switcher's own box are clipped. */
async function clippedTabs(switcher: import('@playwright/test').Locator) {
  return switcher.evaluate((el) => {
    const box = el.getBoundingClientRect()
    return Array.from(el.querySelectorAll('span'))
      .filter((span) => {
        const r = span.getBoundingClientRect()
        if (r.width === 0 || r.height === 0) return true
        const outsideVertically = r.top < box.top - 1 || r.bottom > box.bottom + 1
        const outsideHorizontally = r.left < box.left - 1 || r.right > box.right + 1
        return outsideVertically || outsideHorizontally
      })
      .map((span) => (span as HTMLElement).innerText)
  })
}

test('emoji group switcher shows every tab without clipping on a narrow screen', async ({
  page,
}, testInfo) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))

  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Send', exact: true })).toBeVisible()

  await page.evaluate((data) => {
    ;(window as any).artalk.update({ emoticons: data })
  }, emoticons)

  await page.locator('[aria-label="Emoticons"]').click()
  const switcher = page.locator('.atk-grp-switcher')
  await expect(switcher).toBeVisible()

  const tabs = switcher.locator('span')
  await expect(tabs).toHaveCount(groups.length)

  // Every group tab must render fully inside the switcher box. Before the fix the
  // switcher had a fixed 30px height (position: absolute), so wrapped tabs were
  // pushed below the bar and clipped.
  expect(await clippedTabs(switcher)).toEqual([])

  // The switcher must grow to fit its wrapped rows instead of hiding overflow.
  const overflowY = await switcher.evaluate((el) => el.scrollHeight - el.clientHeight)
  expect(overflowY).toBeLessThanOrEqual(1)

  // The last tab is reachable and still selects its group.
  const lastTab = tabs.nth(groups.length - 1)
  await lastTab.click()
  await expect(lastTab).toHaveClass(/active/)
  await expect(page.locator(`.atk-grp[data-grp-name="${groups[groups.length - 1]}"]`)).toBeVisible()

  await page.screenshot({
    path: testInfo.outputPath('emoji-switcher-narrow.png'),
    animations: 'disabled',
  })

  expect(errors).toEqual([])
})

test('emoji group switcher keeps a single row on a wide screen', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))

  await page.setViewportSize({ width: 1024, height: 800 })
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Send', exact: true })).toBeVisible()

  await page.evaluate((data) => {
    ;(window as any).artalk.update({ emoticons: data })
  }, emoticons)

  await page.locator('[aria-label="Emoticons"]').click()
  const switcher = page.locator('.atk-grp-switcher')
  await expect(switcher).toBeVisible()

  expect(await clippedTabs(switcher)).toEqual([])

  // Desktop appearance is preserved: all tabs stay on one ~30px row.
  const height = await switcher.evaluate((el) => el.clientHeight)
  expect(height).toBeLessThanOrEqual(34)

  expect(errors).toEqual([])
})
