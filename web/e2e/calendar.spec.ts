import { expect } from '@playwright/test';
import { test } from './wall';

// The Calendar on the seeded household, for the board check at wall, laptop
// and phone size (each test is shot at all three by ./shots). The seed has
// an event on both calendars today and one more of the same name at another
// time, so the Day tile's merged block and the sheet's "Not merged" list are
// real here.

test("the calendar shows today's merged event and its sheet lists the near miss", async ({
  page,
  asParent,
}) => {
  expect(asParent).toBeUndefined();
  // The rolling test leaves its setting on for its screenshot: start from the standard.
  const saved = await page.request.put('/api/v1/modules/calendar/settings', {
    data: { settings: { monthView: 'calendar' } },
  });
  expect(saved.ok()).toBe(true);
  await page.goto('/calendar');
  const merged = page.getByRole('button', { name: /^Pick up Fi/ }).first();
  await expect(merged).toBeVisible();
  // One block across Alex's and Jo's columns: it runs from Alex's column to the far edge of Jo's.
  const block = await merged.boundingBox();
  const jo = await page.locator('[data-joined="end"]').first().boundingBox();
  expect((block?.x ?? 0) + (block?.width ?? 0)).toBeGreaterThanOrEqual(
    (jo?.x ?? 0) + (jo?.width ?? 0) - 2,
  );
  await merged.click();
  const sheet = page.getByRole('dialog', { name: 'Pick up Fi' });
  await expect(sheet.getByText('On calendars')).toBeVisible();
  await expect(sheet.getByText('Alex, Google')).toBeVisible();
  await expect(sheet.getByText('Jo, Google')).toBeVisible();
  await expect(sheet.getByText('Not merged')).toBeVisible();
  await expect(sheet.getByText(/different time, so two events/)).toBeVisible();
  // The picture at the end shows the day, not the sheet.
  await page.keyboard.press('Escape');
  await expect(sheet).toBeHidden();
});

test('the rolling month is named, ranged and always has its navigation', async ({
  page,
  asParent,
}) => {
  expect(asParent).toBeUndefined();
  const saved = await page.request.put('/api/v1/modules/calendar/settings', {
    data: { settings: { monthView: 'rolling' } },
  });
  expect(saved.ok()).toBe(true);
  await page.goto('/calendar');
  await expect(page.getByText('Rolling month')).toBeVisible();
  await expect(page.getByText(/^\w{3} \d+ to \w{3} \d+$/)).toBeVisible();
  await expect(page.getByRole('button', { name: 'This week', exact: true }).last()).toHaveAttribute(
    'aria-current',
    'date',
  );
  await expect(page.getByRole('button', { name: 'Later weeks' })).toBeVisible();
  // Five weeks always cross a month: its name is over the 1st.
  await expect(page.getByText(/^(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)$/)).toBeVisible();
});
