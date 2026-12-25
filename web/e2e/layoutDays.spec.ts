import { expect, test } from '@playwright/test';
import { DAYS } from './clock';
import { dayURL, startDay } from './dayServer';
import { measureTheDay } from './layoutGuard';

// The layout guard on the other seeded days (clock.ts DAYS): the same pages
// and sizes as the fixed morning, each day on a server and a seed of its own.
// Each day is its own test so the shards share them out.

test.describe.configure({ mode: 'parallel' });

for (const [day, now] of Object.entries(DAYS)) {
  test(`no page scrolls sideways or overflows a tile at the twelve sizes on ${day}`, async ({
    browser,
  }, info) => {
    test.skip(info.project.name !== 'wall', 'it sets the sizes itself');
    test.setTimeout(540_000);
    const { token, stop } = await startDay(now);
    const context = await browser.newContext({ baseURL: dayURL });
    try {
      await context.addCookies([{ name: 'hd_device', value: token, url: dayURL }]);
      const failures = await measureTheDay(await context.newPage(), day);
      expect(failures, failures.join('\n')).toEqual([]);
    } finally {
      await context.close();
      await stop();
    }
  });
}
