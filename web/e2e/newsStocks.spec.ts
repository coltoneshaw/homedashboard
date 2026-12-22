import { expect } from '@playwright/test';
import { test } from './wall';

// The news and stock tiles on the seeded sample data, one size at a time, for
// the reviewer's picture. The board is the playground's own, design.thing.1,
// the one a parent tries tiles on.
const news = ['1x1', '2x1', '1x2', '2x2', '3x2', '4x1'];
const stocks = ['1x1', '2x1', '1x2', '2x2', '3x2'];

test('news and stocks at every size on the sample data', async ({ page, asParent }, info) => {
  expect(asParent).toBeUndefined();
  for (const [widget, sizes, text] of [
    ['basics.news', news, 'Council confirms new library hours from January'],
    ['basics.stocks', stocks, 'AAPL'],
  ] as const) {
    for (const size of sizes) {
      const saved = await page.request.put('/api/v1/boards/design.thing.1', {
        data: { items: [{ id: widget, widget, size }], grid: { across: 6, down: 3 } },
      });
      expect(saved.ok(), await saved.text()).toBe(true);
      await page.goto('/design/widgets');
      await expect(page.getByText(text).first()).toBeAttached();
      await page.waitForLoadState('networkidle');
      // Tapping anywhere turns the sound on and takes its banner away.
      await page.mouse.click(1, 1);
      await page.screenshot({
        path: `e2e-screenshots/${info.project.name}/${widget.replace('basics.', '')}-${size}.png`,
      });
    }
  }
  await page.request.delete('/api/v1/boards/design.thing.1');
});
