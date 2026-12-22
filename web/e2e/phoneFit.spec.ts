import { expect } from '@playwright/test';
import { test } from './wall';

// At the phone size no text runs out of its box without an ellipsis, and the
// dock is one row that stays in view. Runs only in the phone project.
const pages = [
  { name: 'Today', path: '/today' },
  { name: 'Money', path: '/money' },
] as const;

// Runs in the page. e2e has no DOM types, so it is a string.
const findOverflow = `(() => {
  const out = [];
  for (const element of document.querySelectorAll('body *')) {
    if (element.closest('nav[aria-label="Screens"]')) continue;
    // A visually hidden label is one pixel wide on purpose.
    if (element.clientWidth <= 1) continue;
    if (element.scrollWidth <= element.clientWidth + 1) continue;
    const style = getComputedStyle(element);
    if (style.display === 'inline' || style.overflowX === 'auto' || style.overflowX === 'scroll') continue;
    const hasOwnText = [...element.childNodes].some(
      (node) => node.nodeType === Node.TEXT_NODE && (node.textContent || '').trim() !== '',
    );
    if (!hasOwnText) continue;
    if (style.textOverflow !== 'ellipsis') {
      out.push(element.tagName + ' "' + (element.textContent || '').slice(0, 40) + '"');
    }
  }
  return out;
})()`;

const pageIsWider = `document.documentElement.scrollWidth > document.documentElement.clientWidth`;

for (const target of pages) {
  test(`${target.name} at 390 px: no text is cut off and the dock keeps its faces off the screens`, async ({
    page,
    asParent,
  }, info) => {
    test.skip(info.project.name !== 'phone', 'the phone size only');
    expect(asParent).toBeUndefined();
    await page.goto(target.path);
    await page.waitForLoadState('networkidle');
    await page.screenshot({
      path: info.outputPath(`${target.name.toLowerCase()}-phone.png`),
    });

    expect(await page.evaluate<string[]>(findOverflow)).toEqual([]);

    const dock = page.getByRole('navigation', { name: 'Screens' });
    const box = await dock.boundingBox();
    const link = await dock.getByRole('link').first().boundingBox();
    if (!box || !link) throw new Error('the dock is not on the page');
    // Two rows at most: the screens, and the faces under them.
    expect(box.height).toBeLessThan(link.height * 3);
    // The faces sit under the screens and cover none of them.
    const face = await dock.getByRole('button').first().boundingBox();
    if (!face) throw new Error('the dock has no face');
    expect(face.y).toBeGreaterThanOrEqual(link.y + link.height);
    // In view without scrolling the page.
    expect(box.y + box.height).toBeLessThanOrEqual(844 + 1);
    expect(await page.evaluate<boolean>(pageIsWider)).toBe(false);
  });
}

test('Money is reached by scrolling the dock to the end at 390 px', async ({
  page,
  asParent,
}, info) => {
  test.skip(info.project.name !== 'phone', 'the phone size only');
  expect(asParent).toBeUndefined();
  await page.goto('/today');
  await page.waitForLoadState('networkidle');
  const dock = page.getByRole('navigation', { name: 'Screens' });
  const row = dock.getByRole('link').first().locator('xpath=..');
  await expect(row).toHaveAttribute('data-more', 'true');
  await page.evaluate(`(() => {
    const row = document.querySelector('nav[aria-label="Screens"] [data-more]');
    row.scrollLeft = row.scrollWidth;
  })()`);
  await expect(row).toHaveAttribute('data-more', 'false');
  const money = dock.getByRole('link', { name: 'Money' });
  await expect(money).toBeInViewport();
  await money.click();
  await expect(page).toHaveURL(/\/money/);
});
