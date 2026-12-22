import { readFileSync } from 'node:fs';
import path from 'node:path';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WallScreen } from './WallScreen';

const css = readFileSync(
  path.join(process.cwd(), 'src/shared/ds/layout/WallScreen.module.css'),
  'utf8',
);
const html = readFileSync(path.join(process.cwd(), 'index.html'), 'utf8');

describe('WallScreen dock', () => {
  it('draws the dock in a band, with room left at the end of the screen', () => {
    renderUi(
      <WallScreen
        active="/today"
        nav={[{ to: '/today', label: 'Today', icon: () => null }]}
        people={[]}
        header={<h1>Today</h1>}
      >
        <p>A tile</p>
      </WallScreen>,
    );
    const dock = screen.getByRole('navigation', { name: 'Screens' });
    const band = dock.closest('[class*="band"]');
    expect(band).not.toBeNull();
    expect(band?.previousElementSibling?.className).toMatch(/room/);
  });

  // jsdom draws no CSS, so the rules that hold the band to the window are read from the file.
  it.each([
    ['held to the visible window', /\.band\s*{[^}]*position:\s*fixed;[^}]*bottom:\s*0/],
    ['clear of the home bar', /env\(safe-area-inset-bottom/],
    ['opaque in the page color', /\.band\s*{[^}]*background:\s*var\(--mantine-color-body\)/],
    ['as tall as the visible window', /min-height:\s*100dvh/],
  ])('the band is %s', (_name, rule) => {
    expect(css).toMatch(rule);
  });

  it('lets the page reach under the home bar', () => {
    expect(html).toContain('viewport-fit=cover');
  });
});
