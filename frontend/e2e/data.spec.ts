import { expect, test } from '@playwright/test'

test('a key is written, seen live, changed and deleted', async ({ page, context }, { project }) => {
  const key = `order:${project.name}`
  const live = await context.newPage()
  await live.goto('/changes')
  await expect(live.getByText(/sends them to this page/)).toBeVisible()

  await page.goto('/data')
  await page.getByRole('button', { name: 'Write a key' }).click()
  await page.getByLabel('Key', { exact: true }).fill(key)
  await page.getByLabel('Value', { exact: true }).fill('waiting')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText(`${key} is saved`)).toBeVisible()
  await expect(live.getByRole('listitem').filter({ hasText: key })).toContainText('waiting')

  await page.getByLabel('Key starts with').fill('order:')
  await page.getByRole('button', { name: `Change ${key}` }).click()
  await page.getByLabel('Value', { exact: true }).fill('paid')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('row').filter({ hasText: key })).toContainText('paid')

  await page.getByRole('button', { name: `Delete ${key}` }).click()
  await page.getByRole('button', { name: 'Delete key' }).click()
  await expect(page.getByRole('row').filter({ hasText: key })).toHaveCount(0)
  await expect(live.getByRole('listitem').filter({ hasText: key }).first()).toContainText('Deleted')
})

test('a new token is shown once and can be revoked', async ({ page }) => {
  await page.goto('/tokens')
  await page.getByRole('button', { name: 'Create a token' }).click()
  await page.getByRole('checkbox', { name: 'Write keys' }).click()
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  const value = (await page.getByText(/^qkv_/).textContent()) ?? ''
  const id = value.split('_')[1] ?? ''
  await page.getByRole('button', { name: 'Done' }).click()

  const row = page.getByRole('row').filter({ hasText: id })
  await expect(row).toContainText('Read keys, Write keys')
  await row.getByRole('button', { name: 'Revoke' }).click()
  await page.getByRole('button', { name: 'Revoke token' }).click()
  await expect(row).toContainText('Revoked')
})
