// All 18 V2 screenshots, including the ones that need state set first (the spun wheel and each theme).
// Serve ../boards with support.js next to them on port 8765, copy this file into web/ (so it can import
// playwright) and run: node shoot_v2.mjs <out dir>
import { chromium } from 'playwright';
const out = process.argv[2];
const jobs = [
  ...['Today', 'Kid', 'Rewards', 'Goals', 'GoalPlan', 'NewGoal', 'Year', 'Reset', 'Themes', 'AdminRewards', 'AdminThemes'].map((n) => ['V2' + n, 'V2' + n, null]),
  ['V2Rewards', 'V2Rewards-spun', { done: { j1: true, j2: true }, spent: 20, rot: 2137.5, result: 0, got: 'Pillow fort', spinning: false }],
  ...[['none', 'Everyday'], ['val', 'Valentine'], ['easter', 'Easter'], ['hall', 'Halloween'], ['bday', 'Birthday']].map(([k, n]) => ['V2Themes', 'V2Themes-' + n, { theme: k }]),
  ['V2AdminThemes', 'V2AdminThemes-Halloween', { sel: 4 }],
];
const b = await chromium.launch();
for (const [board, name, st] of jobs) {
  const admin = board.includes('Admin');
  const p = await b.newPage({ viewport: { width: admin ? 1440 : 2560, height: admin ? 900 : 1440 } });
  const errs = [];
  p.on('pageerror', (e) => errs.push(String(e)));
  p.on('console', (m) => { if (m.type() === 'error') errs.push(m.text()); });
  await p.goto('http://127.0.0.1:8765/' + board + '.dc.html');
  await p.waitForTimeout(2500);
  if (st) { await p.evaluate((s) => window.__dc.setState(s), st); await p.waitForTimeout(4800); }
  await p.screenshot({ path: out + '/' + name + '.png' });
  console.log(name, errs.slice(0, 3).join(' | '));
  await p.close();
}
await b.close();
