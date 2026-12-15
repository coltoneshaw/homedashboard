import { expect, test } from '@playwright/test';
import { test as wall } from './wall';

// What only a real browser on the real binary can show: the bundle loads,
// a deep link is served, and an enrolled wall reaches its dashboard. Flows
// through a module's screens are component tests; `docs/testing.md` says
// when one belongs here instead.

test('the app loads and reports healthy', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('API ok')).toBeVisible();
});

test('a deep link serves the app, not a 404', async ({ page }) => {
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByText('Page not found')).toBeVisible();
});

wall('an enrolled wall opens on today, and a parent reaches Admin', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  await page.goto('/today');
  await expect(page.getByRole('button', { name: 'Arrange' })).toBeVisible();
  await page.goto('/admin/people');
  await expect(page.getByRole('heading', { name: 'People' })).toBeVisible();
});
