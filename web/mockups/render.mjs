// Renders the Money redraw mockup to PNGs. Run from web/ with the mockup
// dev server up: node mockups/render.mjs <outdir>
import { chromium } from '@playwright/test';

const base = process.env.MOCKUP_URL ?? 'http://localhost:5599/';
const out = process.argv[2] ?? '/tmp/claude-1000/money-redraw';
const browser = await chromium.launch();

async function shot(file, query, { width, height, scheme, scale = 1, clip }) {
  const context = await browser.newContext({
    viewport: { width, height },
    colorScheme: scheme,
    deviceScaleFactor: scale,
  });
  const page = await context.newPage();
  page.on('pageerror', (error) => console.log('pageerror', error.message));
  await page.goto(`${base}?${query}`);
  await page.waitForSelector('[data-tile]');
  await page.waitForTimeout(1500);
  if (clip) {
    const box = await page.locator('[data-tile]').first().boundingBox();
    await page.screenshot({ path: `${out}/${file}`, clip: box });
  } else {
    await page.screenshot({ path: `${out}/${file}`, fullPage: true });
  }
  await context.close();
}

import { writeFileSync } from 'node:fs';
const only = process.argv[3];
const jobs = {
  wall: () => [
    ...['1', '2'].flatMap((page) => [
      shot(`sheet-wall-light-${page}-before.png`, `view=wall&page=${page}&version=before`, { width: 2560, height: 1440, scheme: 'light' }),
      shot(`sheet-wall-light-${page}.png`, `view=wall&page=${page}&version=after`, { width: 2560, height: 1440, scheme: 'light' }),
      shot(`sheet-wall-dark-${page}.png`, `view=wall&page=${page}&version=after`, { width: 2560, height: 1440, scheme: 'dark' }),
    ]),
    shot('sheet-phone-light.png', 'view=phone&version=after', { width: 390, height: 844, scheme: 'light', scale: 2 }),
    shot('sheet-phone-light-before.png', 'view=phone&version=before', { width: 390, height: 844, scheme: 'light', scale: 2 }),
  ],
  crops: () =>
    [
      ['used', '2x1'],
      ['used', '2x2'],
      ['spend', '2x2'],
      ['spend', '2x1'],
      ['savings', '2x1'],
      ['went', '2x1'],
      ['kidspend', '2x1'],
      ['kidkept', '2x1'],
    ].flatMap(([name, size]) =>
      ['before', 'after'].map((version) =>
        shot(`crop-${name}-${size}-${version}.png`, `view=tile&name=${name}&size=${size}&version=${version}`, {
          width: 2560,
          height: 1440,
          scheme: 'light',
          scale: 2,
          clip: true,
        }),
      ),
    ),
};
jobs.pairs = () =>
  [
    ['used', '2x1', 'Budget used 2x1'],
    ['used', '2x2', 'Budget used 2x2'],
    ['spend', '2x2', 'Spending day by day 2x2'],
    ['spend', '2x1', 'Spending day by day 2x1'],
    ['savings', '2x1', 'All savings 2x1'],
    ['went', '2x1', 'Where the money went 2x1'],
    ['kidspend', '2x1', 'Kid: My spending money 2x1'],
    ['kidkept', '2x1', 'Kid: Spending money left over 2x1'],
  ].map(async ([name, size, title]) => {
    const html = `<body style="margin:0;padding:32px;background:#f1effa;font-family:Nunito,sans-serif;width:max-content"><h2 style="margin:0 0 16px;font-size:44px">${title}</h2><div style="display:flex;gap:48px"><figure style="margin:0"><figcaption style="font-size:36px;margin-bottom:8px">Before</figcaption><img src="crop-${name}-${size}-before.png"></figure><figure style="margin:0"><figcaption style="font-size:36px;margin-bottom:8px">After</figcaption><img src="crop-${name}-${size}-after.png"></figure></div></body>`;
    const file = `${out}/pair-${name}-${size}.html`;
    writeFileSync(file, html);
    const context = await browser.newContext({ viewport: { width: 3600, height: 800 } });
    const page = await context.newPage();
    await page.goto(`file://${file}`);
    await page.waitForLoadState('load');
    await page.screenshot({ path: `${out}/compare-${name}-${size}.png`, fullPage: true });
    await context.close();
  });
for (const [name, make] of Object.entries(jobs)) {
  if (only && only !== name) continue;
  await Promise.all(make());
}
await browser.close();
