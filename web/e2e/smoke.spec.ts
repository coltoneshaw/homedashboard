import { expect, test } from '@playwright/test';

test('the app loads, reports healthy, and round-trips a note', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('API ok')).toBeVisible();

  const body = `e2e note ${String(Date.now())}`;
  await page.getByLabel('New note').fill(body);
  await page.getByRole('button', { name: 'Add' }).click();
  await expect(page.getByText(body)).toBeVisible();

  await page.getByRole('button', { name: `Delete note: ${body}` }).click();
  await expect(page.getByText(body)).toBeHidden();
});

test('a deep link serves the app, not a 404', async ({ page }) => {
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByText('Page not found')).toBeVisible();
});
