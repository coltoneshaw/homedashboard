import { test as base } from '@playwright/test';

/**
`test` for any spec: the same as Playwright's, plus a screenshot of the page
at the end of every test, saved as `e2e-screenshots/<size>/<test>.png` (size
is the project: wall, laptop or phone). CI uploads that folder as an artifact,
so a reviewer can attach the three sizes to a PR. A failure keeps its own
screenshot and trace in `test-results` as before.

`wall.ts` builds on this, so a spec that imports `test` from either gets it.
*/
export const test = base.extend<{ shot: undefined }>({
  shot: [
    async ({ page }, provide, info) => {
      await provide(undefined);
      if (page.isClosed()) return;
      const name = info.title
        .replaceAll(/[^\w]+/g, '-')
        .replaceAll(/^-|-$/g, '')
        .slice(0, 80);
      await page.screenshot({
        path: `e2e-screenshots/${info.project.name}/${name}.png`,
        fullPage: true,
      });
    },
    { auto: true },
  ],
});
