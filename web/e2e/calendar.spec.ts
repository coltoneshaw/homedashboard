import { expect } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { test } from './wall';

// Runs in the page. e2e has no DOM types, so it is a string.
const nothingMoving = `document.getAnimations().every((animation) => animation.playState !== 'running')`;

/**
Waits until the sheet has faded in, so its screenshot is the sheet and not a
frame of the fade: the sheet and the shade behind it are solid, and nothing on
the page is still moving.
*/
async function settled(page: Page, sheet: Locator) {
  await expect(sheet).toHaveCSS('opacity', '1');
  await expect(page.locator('.mantine-Modal-overlay')).toHaveCSS('opacity', '1');
  await page.waitForFunction(nothingMoving);
}

// The Calendar on the seeded household, for the board check at wall, laptop
// and phone size (each test is shot at all three by ./shots). The seed has
// an event on both calendars today and one more of the same name at another
// time, so the Day tile's merged block and the sheet's separate-event line are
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
  await merged.click();
  const sheet = page.getByRole('dialog', { name: 'Pick up Fi' });
  await expect(sheet.getByText("On Alex's and Jo's calendars")).toBeVisible();
  await expect(
    sheet.getByText("Pick up Fi 5:00 to 6:00 on Jo's calendar is a separate event."),
  ).toBeVisible();
  await settled(page, sheet);
});

test('the calendar month shows all seven days inside its tile', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  const saved = await page.request.put('/api/v1/modules/calendar/settings', {
    data: { settings: { monthView: 'calendar' } },
  });
  expect(saved.ok()).toBe(true);
  await page.goto('/calendar');
  // The month's own box is as wide as its tile; a week too wide for it runs out
  // of it, and the tile cuts that off.
  const tile = page.locator('[data-month-days]');
  await expect(tile).toBeVisible();
  const box = await tile.boundingBox();
  if (!box) throw new Error('the month is not on the page');
  for (const day of ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']) {
    const name = await tile.getByText(day, { exact: true }).boundingBox();
    if (!name) throw new Error(`${day} is not in the month tile`);
    expect(name.x, `${day} starts inside the tile`).toBeGreaterThanOrEqual(box.x);
    expect(name.x + name.width, `${day} ends inside the tile`).toBeLessThanOrEqual(
      box.x + box.width + 1,
    );
  }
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

// jsdom has no layout, so only a browser can show the full sheet keeping its
// height: the month and the day columns each get real room (collapsed, they
// were under 100 px), not a sliver.
for (const size of [
  { name: 'laptop', width: 1440, height: 900 },
  { name: 'phone', width: 390, height: 844 },
]) {
  test(`the full calendar sheet gives the day and the month their height at ${size.name} size`, async ({
    page,
    asParent,
  }, info) => {
    test.skip(info.project.name !== 'wall', 'the sizes are set in the test itself');
    expect(asParent).toBeUndefined();
    const saved = await page.request.put('/api/v1/modules/calendar/settings', {
      data: { settings: { monthView: 'calendar' } },
    });
    expect(saved.ok()).toBe(true);
    // An alert stands in the band under the top bar: the page sits below it, so
    // the button is pressed by a real click, with nothing over it.
    await page.route('**/api/v1/notices', (route) =>
      route.fulfill({
        json: {
          notices: [
            {
              id: 9001,
              type: 'house.doorbell',
              module: 'house',
              kind: 'event',
              level: 'attention',
              subject: '',
              title: 'Someone is at the front door',
              detail: '',
              count: 1,
              createdAt: '2026-12-14T08:00:00Z',
            },
          ],
        },
      }),
    );
    await page.setViewportSize({ width: size.width, height: size.height });
    await page.goto('/calendar');
    await expect(page.getByRole('region', { name: 'Alerts' })).toBeVisible();
    await page.getByRole('button', { name: "Open Everyone's day full screen" }).first().click();
    const sheet = page.getByRole('dialog', { name: 'Calendar' });
    await settled(page, sheet);
    for (const [what, part] of [
      ['the month', sheet.locator('[data-month-days]')],
      ['the day', sheet.locator('[data-person]').first()],
    ] as const) {
      await expect(part).toBeVisible();
      const box = await part.boundingBox();
      expect(box?.height ?? 0, `${what} has room in the sheet`).toBeGreaterThan(200);
    }
  });
}
