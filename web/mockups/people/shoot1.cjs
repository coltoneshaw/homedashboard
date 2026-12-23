// Quick single shot: node shoot1.cjs "query" W H out.png
const { chromium } = require('../../node_modules/@playwright/test');
(async () => {
  const [qs, w, h, out] = process.argv.slice(2);
  const b = await chromium.launch();
  const p = await b.newPage({ viewport: { width: +w, height: +h } });
  await p.goto('http://127.0.0.1:8507/mockups/people/screen.html?' + qs);
  await p.waitForTimeout(300);
  await p.screenshot({ path: out });
  await b.close();
})();
