import { expect, test } from '@playwright/test'

test('a stopped leader is replaced and comes back', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByText('5 of 5 nodes running')).toBeVisible()
  const leader = page.getByRole('button', { name: /, Leader$/ })
  const former = (await leader.getAttribute('aria-label'))?.split(',')[0]

  await page.getByRole('button', { name: 'Stop the leader' }).click()
  await expect(page.getByText(`You stopped ${former}`).first()).toBeVisible()
  await expect(
    page.getByRole('heading', { name: /leads now\. ?No write was lost\./ }),
  ).toBeVisible()
  await expect(page.getByText(/confirmed, 0 lost/)).toBeVisible()
  await expect(leader).not.toHaveAccessibleName(`${former}, Leader`)

  await page.getByRole('button', { name: `Start ${former}` }).click()
  await expect(page.getByRole('heading', { name: /All 5 nodes agree/ })).toBeVisible()
  await expect(
    page.getByText(new RegExp(`${former} copied the .* that it missed`)).first(),
  ).toBeVisible()
})
