import { chromium } from 'playwright';
const R = process.argv[2];
const names = process.argv.slice(3);
const b = await chromium.launch();
for (const n of names) {
  const admin = n.includes('Admin');
  const w = admin ? 1440 : 2560, h = admin ? 900 : 1440;
  const p = await b.newPage({ viewport: { width: w, height: h } });
  const errs = [];
  p.on('pageerror', (e) => errs.push(String(e)));
  p.on('console', (m) => { if (m.type() === 'error') errs.push(m.text()); });
  await p.goto('http://127.0.0.1:8765/' + n + '.dc.html');
  await p.waitForTimeout(2500);
  await p.screenshot({ path: R + '/shots/' + n + '.png' });
  const sw = await p.evaluate(() => [document.documentElement.scrollWidth, document.documentElement.scrollHeight]);
  console.log(n, sw.join('x'), errs.slice(0, 3).join(' | '));
  await p.close();
}
await b.close();
