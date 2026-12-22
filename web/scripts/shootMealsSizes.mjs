// Screenshots of the Meals size sheet (COL-233). Run from web/ with
// `VITE_PORT=5499 yarn vite` serving, then: node scripts/shootMealsSizes.mjs
import { chromium } from '@playwright/test';

const base = process.env.MOCKUP_URL ?? 'http://localhost:5499/mockups/meals-sizes.html';
const out = new URL('../../docs/design/screenshots/meals-sizes/', import.meta.url).pathname;
const sections = ['tonight', 'week', 'days', 'groceries', 'stock'];

const browser = await chromium.launch();
const settle = async (page) => {
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(2500);
};

const wall = await browser.newPage({ viewport: { width: 2600, height: 1400 } });
wall.on('pageerror', (error) => console.error('page error', error.message));
await wall.goto(base);
await wall.waitForSelector('#stock');
await settle(wall);
for (const [index, id] of sections.entries()) {
  await wall.locator(`#${id}`).screenshot({ path: `${out}wall-${index + 1}-${id}.png` });
}
await wall.close();

for (const half of ['1']) {
  const phone = await browser.newPage({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 2,
  });
  phone.on('pageerror', (error) => console.error('page error', error.message));
  await phone.goto(`${base}?phone=${half}`);
  await settle(phone);
  await phone.screenshot({ path: `${out}phone-${half}.png`, fullPage: true });
  await phone.close();
}
await browser.close();
