// Wall and phone screenshots of V3 boards. Run from a folder that has playwright:
//   CHROME=/path/to/chrome node shoot_v3.mjs <boards dir> <out dir> <name>...
import { chromium } from 'playwright';
const [dir, out, ...names] = process.argv.slice(2);
const b = await chromium.launch({ executablePath: process.env.CHROME });
for (const n of names) {
  for (const [k, w, h, full] of [['wall', 2560, 1440, false], ['phone', 390, 844, true]]) {
    const p = await b.newPage({ viewport: { width: w, height: h } });
    const errs = [];
    p.on('pageerror', (e) => errs.push(String(e)));
    await p.goto('file://' + dir + '/' + n + '.html');
    await p.waitForTimeout(1500);
    const sw = await p.evaluate(() => [document.documentElement.scrollWidth, document.documentElement.scrollHeight]);
    await p.screenshot({ path: out + '/' + n + '-' + k + '.png', fullPage: full });
    console.log(n, k, sw.join('x'), errs.join('|'));
    await p.close();
  }
}
await b.close();
