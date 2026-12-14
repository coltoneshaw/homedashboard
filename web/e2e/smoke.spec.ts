import { expect, test } from '@playwright/test';

test('the app loads and reports healthy', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('API ok')).toBeVisible();
  await expect(page.getByText('Running')).toBeVisible();
});

test('a deep link serves the app, not a 404', async ({ page }) => {
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByText('Page not found')).toBeVisible();
});
