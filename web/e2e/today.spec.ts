import { expect } from '@playwright/test';
import type { Page } from '@playwright/test';
import { eveningURL } from './clock';
import { family } from './family';
import { test } from './wall';

// The Today journey on the seeded family, at wall and phone size (the
// config's projects; laptop runs it too). The household's clock is fixed, by
// `playwright.config.ts`: Monday 14 December 2026 at 07:30 on the server
// under test, and 19:30 the same day on a second server for the evening.
// The seed's events are relative to that day: Jo's school run at 8:00 and
// Alex's stand-up at 9:00 today, Alex's eye test at 9:00 and Jo's swim class
// at 16:00 tomorrow.

const evening = eveningURL;
// A tile has no role to find it by: it is the smallest box holding its label and a row of it.
const tile = (page: Page, label: string, row: string) =>
  page
    .locator('div')
    .filter({ has: page.getByText(label, { exact: true }) })
    .filter({ has: page.getByText(row, { exact: true }) })
    .last();
// A leave time is the large time on a row of Leave times; the Day tile has none.
const leaveTime = (page: Page, time: string) =>
  page.getByRole('heading', { level: 2, name: time, exact: true });

// The date is never cut: the header shows it whole when it fits with room to
// spare and short when it does not. At the phone's width it does not.
const date = (page: Page) =>
  page
    .getByText(test.info().project.name === 'phone' ? 'Mon, Dec 14' : 'Monday, December 14', {
      exact: true,
    })
    .filter({ visible: true });

test.describe('Today on the seeded family', () => {
  test('opens on real data: the day, dinner, the week and one card per person', async ({
    page,
  }) => {
    await page.goto('/today');
    await expect(date(page)).toBeVisible();
    await expect(page.getByText('Dinner tonight')).toBeVisible();
    await expect(page.getByText('This week').first()).toBeVisible();
    for (const person of family) {
      await expect(
        page.getByRole('button', { name: new RegExp(person.name) }).first(),
      ).toBeVisible();
    }
    // The seeded household has three people; the fourth persona is not on its board.
    await expect(page.getByText('Wren', { exact: true })).toHaveCount(0);
  });

  test('a school morning shows each seeded person their leave time', async ({ page }) => {
    await page.goto('/today');
    const leave = tile(page, 'Leave times', 'Jo');
    await expect(leave).toBeVisible();
    // Jo's school run is at 8:00 and Alex's stand-up at 9:00.
    await expect(leave.getByText('Alex', { exact: true })).toBeVisible();
    await expect(leaveTime(page, '8:00 AM')).toBeVisible();
    await expect(leaveTime(page, '9:00 AM')).toBeVisible();
    await expect(page.getByText("Tomorrow's plan")).toHaveCount(0);
  });

  test('in the evening Tomorrow’s plan takes its place', async ({ page }) => {
    await page.goto(`${evening}/today`);
    await expect(date(page)).toBeVisible();
    const plan = tile(page, "Tomorrow's plan", 'Swim class');
    await expect(plan).toBeVisible();
    await expect(plan.getByText('Eye test', { exact: true })).toBeVisible();
    await expect(page.getByText('Leave times')).toHaveCount(0);
  });

  test('tapping a person’s face and name opens their page', async ({ page }) => {
    await page.goto('/today');
    await page.getByRole('button', { name: "Open Fi's page" }).click();
    await expect(page).toHaveURL(/\/me\/\d+$/);
  });

  // The seed has a calendar for Fi that a parent has not shown, with an event at 8:00 today and
  // at 8:00 tomorrow. Were it shown, Fi would have a leave time and tomorrow a first item.
  test('an event Calendar hides from the wall does not appear', async ({ page }) => {
    await page.goto('/today');
    await expect(leaveTime(page, '8:00 AM')).toBeVisible();
    // Jo's school run is also at 8:00, so one row there is Jo's and none is Fi's.
    await expect(leaveTime(page, '8:00 AM')).toHaveCount(1);
    await expect(page.getByText('Hidden school trip')).toHaveCount(0);
    await page.goto(`${evening}/today`);
    await expect(tile(page, "Tomorrow's plan", 'Swim class')).toBeVisible();
    await expect(page.getByText('Hidden tomorrow trip')).toHaveCount(0);
    await page.goto('/calendar');
    await expect(page.getByText('Hidden school trip')).toHaveCount(0);
  });
});
