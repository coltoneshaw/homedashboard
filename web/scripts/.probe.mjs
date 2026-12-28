import { chromium } from '@playwright/test';
import fs from 'node:fs';
const S = '/tmp/claude-1000/s/966228791575/scratchpad';
const base = 'http://localhost:5405';
const code = fs.readFileSync(S + '/code', 'utf8').trim();
const [, , path = '/', w = '2560', h = '1440', action = ''] = process.argv;
const browser = await chromium.launch();
const st = S + '/state.json';
let ctx;
if (fs.existsSync(st))
  ctx = await browser.newContext({ viewport: { width: +w, height: +h }, storageState: st });
else {
  ctx = await browser.newContext({ viewport: { width: +w, height: +h } });
  const r1 = await ctx.request.post(base + '/api/v1/session/device', { data: { token: code } });
  const r2 = await ctx.request.post(base + '/api/v1/session/pin', { data: { pin: '1234' } });
  console.log('auth', r1.status(), r2.status());
  await ctx.storageState({ path: st });
}
const page = await ctx.newPage();
if (process.env.OFFLINE_HOUSE)
  await page.route('**/api/v1/house', async (r) => {
    const res = await r.fetch();
    const j = await res.json();
    j.isConnected = false;
    await r.fulfill({ response: res, json: j });
  });
await page.goto(base + path, { waitUntil: 'networkidle' });
const run = new Function('page', 'S', `return (async()=>{${action}})()`);
const out = await run(page, S);
if (out !== undefined) console.log(typeof out === 'string' ? out : JSON.stringify(out, null, 1));
await browser.close();
