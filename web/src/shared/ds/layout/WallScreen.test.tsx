import { readFileSync } from 'node:fs';
import path from 'node:path';
import { useQueryClient } from '@tanstack/react-query';
import { screen, waitFor } from '@testing-library/react';
import { useEffect } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WallScreen } from './WallScreen';

const css = readFileSync(
  path.join(process.cwd(), 'src/shared/ds/layout/WallScreen.module.css'),
  'utf8',
);
const html = readFileSync(path.join(process.cwd(), 'index.html'), 'utf8');

function StartsARead() {
  const client = useQueryClient();
  useEffect(() => {
    void client.query({ queryKey: ['tile'], queryFn: () => new Promise<string>(() => undefined) });
  }, [client]);
  return <p>A tile</p>;
}

describe('WallScreen main region', () => {
  it('is busy on its very first render, before its tiles have begun to read', () => {
    renderUi(
      <WallScreen active="/today" nav={[]} people={[]} header={<h1>Today</h1>}>
        <StartsARead />
      </WallScreen>,
    );
    expect(screen.getByRole('main')).toHaveAttribute('aria-busy', 'true');
  });

  it('is the page main, and not busy once nothing is loading', async () => {
    renderUi(
      <WallScreen active="/today" nav={[]} people={[]} header={<h1>Today</h1>}>
        <p>A tile</p>
      </WallScreen>,
    );
    const main = screen.getByRole('main');
    await waitFor(() => {
      expect(main).not.toHaveAttribute('aria-busy');
    });
  });
});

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
    [
      'faded in above the dock, with no hard edge',
      /\.band::before\s*{[^}]*linear-gradient\([^}]*transparent\)/,
    ],
    ['opaque in the page color', /\.band\s*{[^}]*background:\s*var\(--mantine-color-body\)/],
    ['as tall as the visible window', /min-height:\s*100dvh/],
  ])('the band is %s', (_name, rule) => {
    expect(css).toMatch(rule);
  });

  // The dock is cut off when its band is held to something taller than the window: a top offset, a transform, or a sticky band with no bottom to stick to.
  it.each([
    ['sets no top', /\.band\s*{[^}]*(?<![-\w])top:/],
    ['sets no transform', /\.band\s*{[^}]*(?<![-\w])transform:/],
    ['is never a fixed height', /\.band\s*{[^}]*(?<![-\w])height:/],
  ])('the band %s', (_name, rule) => {
    expect(css).not.toMatch(rule);
  });

  it('keeps the bottom offset where the band sticks on the wall', () => {
    const wall = css.slice(css.indexOf('@media (min-width: 120em)'));
    expect(wall).toMatch(/position:\s*sticky/);
    expect(css).toMatch(/\.band\s*{[^}]*bottom:\s*0/);
  });

  it('lets the page reach under the home bar', () => {
    expect(html).toContain('viewport-fit=cover');
  });
});
