import { expect } from '@playwright/test';
import { test } from './shots';
import { test as wall } from './wall';

// What only a real browser on the real binary can show: the bundle loads,
// a deep link is served, and an enrolled wall reaches its dashboard. Flows
// through a module's screens are component tests; `docs/testing.md` says
// when one belongs here instead.

test('the app loads and reports healthy', async ({ page }) => {
  await page.goto('/status');
  await expect(page.getByText('API ok')).toBeVisible();
});

test('a browser that is not enrolled sees its code on a deep link', async ({ page }) => {
  // Each address may hold two live codes, and every project of this run asks from one address: the
  // code itself is the server's own test, here it is what the screen does with one.
  await page.route('**/api/v1/session/claim', (route) =>
    route.fulfill(
      route.request().method() === 'POST'
        ? {
            status: 201,
            json: { code: 'K7QM-3XPD', expiresAt: '2099-01-01T00:00:00Z', pollSeconds: 3 },
          }
        : { json: { state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' } },
    ),
  );
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByText('Add this screen')).toBeVisible();
});

// No stub: whatever the real server answers a browser with no cookie, the page is never blank.
test('a browser with no device cookie never gets a blank page', async ({ page }) => {
  await page.goto('/');
  await expect(
    page.getByRole('heading', { name: /Add this screen|Too many codes|No code/ }),
  ).toBeVisible();
});

wall('a deep link serves the app, not a 404', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByText('Page not found')).toBeVisible();
});

wall('an enrolled wall opens on today, and a parent reaches Admin', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  await page.goto('/today');
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  // A narrow header folds its controls under More.
  const more = page.getByRole('button', { name: 'More controls', exact: true });
  if (await more.isVisible()) await more.click();
  await expect(page.getByRole('button', { name: 'Arrange' })).toBeVisible();
  await page.goto('/admin/people');
  await expect(page.getByRole('heading', { name: 'People' })).toBeVisible();
});

// The screens that draw what the real server sends about outside systems. A
// component test answers with fixtures, so a list the server sends as null
// only shows here.
wall('a parent sees the integrations, the logs and the calendars', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  await page.goto('/admin/integrations');
  const built = page.getByRole('list', { name: 'Integrations' });
  await expect(built.getByRole('listitem', { name: 'Google Calendar' })).toBeVisible();
  await expect(built.getByRole('listitem', { name: 'YNAB' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Planned' })).toBeVisible();
  // An integration's own link narrows the log to it.
  await built
    .getByRole('listitem', { name: 'Google Calendar' })
    .getByRole('link', { name: 'Logs' })
    .click();
  await expect(page.getByRole('heading', { name: 'Logs' })).toBeVisible();
  await expect(page).toHaveURL(/about=google_calendar/);
  await page.goto('/admin/logs');
  // Signing in as a parent was a change made through the API: it is here.
  await page.getByRole('rowheader').first().click();
  await expect(page.getByLabel('The record as JSON')).toBeVisible();
  await page.getByRole('button', { name: 'Close the panel' }).click();
  // Narrowed to errors, of which a new household has none.
  await page.goto('/admin/logs?level=error');
  await expect(page.getByText('Nothing matches', { exact: true })).toBeVisible();
  await page.goto('/admin/calendar');
  // The seeded family has five calendars: one each for its two parents, a health one, Fi's school one, which is hidden,
  // and Fi's own. They are named when seeded, before the house personas rename the people.
  // A row on a wide screen, a card on a phone.
  await expect(
    page.getByRole('rowheader').or(page.locator('main [role="list"] > [role="listitem"]')),
  ).toHaveCount(5);
  await expect(page.getByText('No calendars yet.')).toHaveCount(0);
});
