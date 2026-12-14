import { execFileSync } from 'node:child_process';
import { type Page, expect, test } from '@playwright/test';
import { serverEnvironment } from '../playwright.config';

/**
The way in, from an empty database, exactly as the README gives it: two host
commands make the first parent and the first screen, the screen's link enrols
this browser, the parent's PIN opens Admin. Nothing is ticked or changed.
*/

const PARENT = 'Sam';
const PIN = '2468';
const SCREEN = 'Smoke test wall';

/**
Runs one of the binary's host commands against the database under test and
returns what it printed.
*/
function host(...words: string[]): string {
  const binary = process.env['E2E_BIN'];
  if (binary === undefined) throw new Error('E2E_BIN is not set: run `make ui-e2e`');
  return execFileSync(binary, words, {
    env: { ...process.env, ...serverEnvironment },
    encoding: 'utf8',
  });
}

/**
Fails the test on anything the browser complains about: an uncaught error, a
console error, a request the Content-Security-Policy refused.
*/
function watchForErrors(page: Page): string[] {
  const problems: string[] = [];
  page.on('pageerror', (error) => {
    problems.push(String(error));
  });
  page.on('console', (message) => {
    if (message.type() === 'error') problems.push(message.text());
  });
  return problems;
}

/**
What the host commands made, for the tests to use.
*/
const made = { enrolUrl: '' };

test.beforeAll(() => {
  host('parent', 'add', PARENT, '--pin', PIN);
  const printed = host('device', 'add', SCREEN, '--kind', 'wall');
  const link = /https?:\/\/\S+\/enroll#\S+/.exec(printed)?.[0];
  if (link === undefined) throw new Error(`device add printed no enrol link:\n${printed}`);
  made.enrolUrl = link;
});

// The wall as it hangs: the 27-inch panel at 1.5x scaling.
test.use({ viewport: { width: 2560, height: 1440 } });

test('a browser that is not enrolled is told how to set it up', async ({ page }) => {
  const problems = watchForErrors(page);
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'This screen is not set up' })).toBeVisible();
  await expect(page.getByRole('navigation')).toHaveCount(0);

  // Admin is no way round it.
  await page.goto('/admin/people');
  await expect(page.getByRole('heading', { name: 'This screen is not set up' })).toBeVisible();
  expect(problems).toEqual([]);
});

test('enrol with a device link, see the wall, unlock with a PIN, open Admin', async ({ page }) => {
  const problems = watchForErrors(page);

  // The link from `device add` enrols this browser and opens the wall.
  await page.goto(made.enrolUrl);
  await page.waitForURL('/');
  expect(new URL(page.url()).hash).toBe('');

  // The wall shell, in the Blocks style: the dock with every screen and the faces.
  const dock = page.getByRole('navigation', { name: 'Wall' });
  await expect(dock).toBeVisible();
  await expect(dock.getByRole('link', { name: 'Today' })).toHaveAttribute('aria-current', 'page');
  for (const name of ['Calendar', 'Chores', 'Meals', 'Goals', 'House', 'Movies', 'Money']) {
    await expect(dock.getByRole('link', { name, exact: true })).toBeVisible();
  }
  await expect(dock.getByRole('button', { name: 'Talk to me' })).toBeVisible();
  await expect(dock.getByRole('button', { name: 'Read to me' })).toBeVisible();
  await expect(dock.getByRole('link', { name: PARENT })).toBeVisible();
  await expect(page.locator('[data-wall]')).toHaveAttribute('data-wall-mode', 'canvas');
  // The wall's own type, loaded from the binary and not from a CDN. (A string,
  // because this file is checked as Node code and has no `document`.)
  const hasWallFont = await page.evaluate<boolean>(
    `document.fonts.load('700 20px "Fredoka Variable"').then((faces) => faces.length > 0)`,
  );
  expect(hasWallFont).toBe(true);

  // The dock moves between screens without a reload.
  await dock.getByRole('link', { name: 'Goals', exact: true }).click();
  await expect(page).toHaveURL('/goals');
  await expect(dock.getByRole('link', { name: 'Goals', exact: true })).toHaveAttribute(
    'aria-current',
    'page',
  );

  // The enrolment is a cookie: a reload is still the wall.
  await page.reload();
  await expect(page.getByRole('navigation', { name: 'Wall' })).toBeVisible();

  // Admin asks for a parent's PIN first. A wrong one is refused in words.
  await page.goto('/admin');
  const pad = page.getByRole('dialog', { name: 'Parents only' });
  await expect(pad.getByText(`${PARENT}, enter your PIN`)).toBeVisible();
  await expect(page.getByRole('heading', { name: 'People', level: 2 })).toHaveCount(0);
  for (const digit of '0000') await pad.getByRole('button', { name: digit, exact: true }).click();
  await pad.getByRole('button', { name: 'Unlock' }).click();
  await expect(pad.getByText('Wrong PIN. 4 tries left.')).toBeVisible();

  // The PIN from `parent add` opens it.
  for (const digit of PIN) await pad.getByRole('button', { name: digit, exact: true }).click();
  await pad.getByRole('button', { name: 'Unlock' }).click();
  await expect(page).toHaveURL('/admin/people');
  await expect(page.getByRole('heading', { name: 'People', level: 2 })).toBeVisible();
  const parent = page.getByRole('row', { name: new RegExp(PARENT) });
  await expect(parent).toContainText('Parent');
  await expect(parent).toContainText('Has a PIN');
  await expect(page.getByText('API ok')).toBeVisible();

  // Devices and settings knows this screen as the one `device add` made.
  await page.getByRole('link', { name: 'Devices and settings' }).click();
  const screen = page.getByRole('row', { name: new RegExp(SCREEN) });
  await expect(screen).toContainText('This screen');
  await expect(page.getByRole('combobox', { name: /^Timezone/ })).toHaveValue('America/Chicago');

  // And back to the wall.
  await page.getByRole('link', { name: 'Back to the wall' }).click();
  await expect(page).toHaveURL('/');
  await expect(page.getByRole('navigation', { name: 'Wall' })).toBeVisible();

  // The wrong PIN is the one complaint the browser may have: its 401 in the log.
  expect(problems.filter((problem) => !problem.includes('status of 401'))).toEqual([]);
});

test('a deep link serves the app, not a 404', async ({ page }) => {
  const response = await page.goto('/some/client/route');
  expect(response?.status()).toBe(200);
  await expect(page.getByRole('heading', { name: 'Page not found' })).toBeVisible();
});
