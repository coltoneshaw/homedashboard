// Renders every state of the claim mockup at wall, laptop and phone, then a
// contact sheet per screen. Run from web/ with the mockup server up:
// node mockups/claim/render.mjs <outdir>
import { mkdirSync, writeFileSync } from 'node:fs';
import { chromium } from '@playwright/test';

const base = process.env.MOCKUP_URL ?? 'http://localhost:5598/';
const out = process.argv[2] ?? '/tmp/claude-1000/claim-design';
mkdirSync(out, { recursive: true });

// Each is drawn 420 tall on the sheet.
const sizes = [
  { name: 'wall', width: 2560, height: 1440, scale: 1 },
  { name: 'desktop', width: 1920, height: 1080, scale: 1 },
  { name: 'laptop', width: 1440, height: 900, scale: 1 },
  { name: 'small-laptop', width: 1280, height: 800, scale: 1 },
  { name: 'tablet', width: 1024, height: 768, scale: 1 },
  { name: 'tablet-tall', width: 768, height: 1024, scale: 1 },
  { name: 'phone', width: 390, height: 844, scale: 2 },
].map((size) => ({ ...size, shown: Math.round((size.width * 420) / size.height) }));

// Every width from a small phone to the wall, for sideways scroll.
const sweep = [];
for (let width = 320; width <= 2560; width += 40) sweep.push(width);
const overflow = [];

async function sideways(screen, state) {
  const context = await browser.newContext({ viewport: { width: 320, height: 800 } });
  const page = await context.newPage();
  await page.goto(`${base}?screen=${screen}&state=${state}`, { timeout: 120000 });
  await page.waitForSelector('[data-ready]');
  for (const width of sweep) {
    await page.setViewportSize({ width, height: Math.round(width * 0.6) + 300 });
    await page.waitForTimeout(60);
    const wide = await page.evaluate(() => document.documentElement.scrollWidth);
    if (wide > width) overflow.push(`${screen}-${state} at ${width}: ${wide}`);
  }
  await context.close();
}

const screens = {
  A: {
    title: 'A. A browser that is not enrolled',
    states: [
      ['waiting', 'Waiting for a parent'],
      ['ran-out', 'Code ran out'],
      ['too-many', 'Too many codes'],
      ['claimed', 'Claimed'],
    ],
  },
  B: {
    title: 'B. First time',
    states: [
      ['code', 'Setup code'],
      ['wrong-code', 'Wrong code'],
      ['too-many', 'Too many tries'],
      ['new-parent', 'No parent yet: the first parent'],
      ['existing-parent', 'A parent exists: their PIN'],
      ['wrong-pin', 'Wrong PIN'],
      ['done', 'Set up'],
    ],
  },
  C: {
    title: 'C. Admin, Devices, Add a device',
    states: [
      ['code', 'Type the code'],
      ['wrong-code', 'Wrong code'],
      ['too-many', 'Too many tries'],
      ['check', 'Check: same network'],
      ['other-network', 'Check: another network'],
      ['name-taken', 'Name taken'],
      ['done', 'Done'],
    ],
  },
};

const browser = await chromium.launch();

async function shot(screen, state, size) {
  const context = await browser.newContext({
    viewport: { width: size.width, height: size.height },
    deviceScaleFactor: size.scale,
    colorScheme: 'light',
  });
  const page = await context.newPage();
  page.on('pageerror', (error) => console.log('pageerror', screen, state, error.message));
  await page.goto(`${base}?screen=${screen}&state=${state}`, { timeout: 120000 });
  await page.waitForSelector('[data-ready]');
  await page.waitForTimeout(800);
  const file = `${screen}-${state}-${size.name}.png`;
  await page.screenshot({ path: `${out}/${file}`, fullPage: true });
  await context.close();
  return file;
}

for (const [screen, { title, states }] of Object.entries(screens)) {
  if (process.env.ONLY && process.env.ONLY !== screen) continue;
  const rows = [];
  for (const [state, caption] of states) {
    const files = [];
    for (const size of sizes) files.push(await shot(screen, state, size));
    await sideways(screen, state);
    rows.push(
      `<section><h2>${caption}</h2><div class="row">${files
        .map(
          (file, index) =>
            `<figure><figcaption>${sizes[index].name} ${sizes[index].width}x${sizes[index].height}</figcaption><img src="${file}" style="width:${sizes[index].shown}px"></figure>`,
        )
        .join('')}</div></section>`,
    );
  }
  const html = `<!doctype html><html><head><style>
body{margin:0;padding:40px;background:#2b2d33;color:#f4f4f6;font-family:Nunito,system-ui,sans-serif;width:max-content}
.row{flex-wrap:nowrap}
h1{font-size:48px;margin:0 0 24px}h2{font-size:34px;margin:32px 0 12px}
.row{display:flex;gap:32px;align-items:flex-start}figure{margin:0}
figcaption{font-size:22px;color:#b9bcc6;margin-bottom:8px}img{display:block;border:2px solid #555;background:#fff}
</style></head><body><h1>${title}</h1>${rows.join('')}</body></html>`;
  const file = `${out}/sheet-${screen}.html`;
  writeFileSync(file, html);
  const context = await browser.newContext({ viewport: { width: 4200, height: 1000 } });
  const page = await context.newPage();
  await page.goto(`file://${file}`);
  await page.waitForLoadState('load');
  await page.screenshot({ path: `${out}/sheet-${screen}.png`, fullPage: true });
  await context.close();
  console.log(`${out}/sheet-${screen}.png`);
}
console.log(overflow.length ? `Sideways scroll:\n${overflow.join('\n')}` : 'No sideways scroll from 320 to 2560');
await browser.close();
