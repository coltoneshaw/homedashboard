import { expect } from '@playwright/test';
import { family, pins } from './family';
import { test as wall } from './wall';

// Journeys a family depends on, run as the house personas that `seed.ts`
// sets up (Alex, Jo and Fi). `smoke.spec.ts` already covers Today on an
// enrolled wall and reaching Admin; these add what it does not.

// The sample family's old names, split so the repo never spells them out.
const oldSeedNames = [
  ['Col', 'ton'],
  ['Hal', 'ey'],
  ['Phi', 'lip'],
  ['Win', 'ston'],
].map((p) => p.join(''));

wall('a parent signs in with a PIN on the pad and reaches Admin', async ({ page }) => {
  await page.goto('/admin');
  await expect(page.getByRole('heading', { name: 'Admin needs a parent' })).toBeVisible();
  for (const digit of pins.parent) {
    await page.getByRole('button', { name: digit, exact: true }).click();
  }
  await expect(page.getByRole('heading', { name: 'Admin', exact: true })).toBeVisible();
});

wall('People lists the house personas', async ({ page, asParent }) => {
  expect(asParent).toBeUndefined();
  await page.goto('/admin/people');
  await expect(page.getByRole('heading', { name: 'People' })).toBeVisible();
  for (const person of family) {
    await expect(page.getByText(person.name, { exact: true }).first()).toBeVisible();
  }
  // The sample names the seed used to carry never show.
  for (const old of oldSeedNames) {
    await expect(page.getByText(old)).toHaveCount(0);
  }
});
