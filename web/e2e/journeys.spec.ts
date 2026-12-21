import { expect } from '@playwright/test';
import { family, pins } from './family';
import { test as wall } from './wall';

// The smoke journeys a family depends on, run against the fixture family
// (Alex, Jo, Finn and Wren) that `seed.ts` sets up. Each one is here because
// only the real binary in a real browser shows it.

wall('a parent signs in with a PIN on the pad and reaches Admin', async ({ page }) => {
  await page.goto('/admin');
  await expect(page.getByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
  for (const digit of pins.parent) {
    await page.getByRole('button', { name: digit, exact: true }).click();
  }
  await expect(page.getByRole('heading', { name: 'Admin', exact: true })).toBeVisible();
});

wall('People lists the fixture family', async ({ page, asParent: _ }) => {
  await page.goto('/admin/people');
  await expect(page.getByRole('heading', { name: 'People' })).toBeVisible();
  // Exactly the four, in household order: nobody from the binary's own
  // sample family is left behind. The name cell may lead with the avatar's
  // initial, so each name is matched at the end of its cell.
  const nameCells = page.locator('tbody tr td:first-child');
  await expect(nameCells).toHaveCount(family.length);
  for (const [index, person] of family.entries()) {
    await expect(nameCells.nth(index)).toHaveText(new RegExp(`${person.name}$`));
  }
});

wall('Today opens for the enrolled wall', async ({ page }) => {
  await page.goto('/today');
  await expect(page).toHaveURL(/\/today/);
  await expect(page.getByText('Page not found')).toHaveCount(0);
});

// Needs a chores module that keeps rows: on main, `internal/chores` is
// still the Foundation stub that answers every question with nothing, so
// there is no chore to tick. Turn this on when the module lands.
wall.skip('a chore ticked on one screen shows on another', () => {
  // Two browser contexts on the same enrolled wall: tick on the first,
  // expect it done on the second without a reload.
});
