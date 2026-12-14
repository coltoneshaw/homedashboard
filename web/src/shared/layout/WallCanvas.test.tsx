import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { everydayTheme } from '@/shared/theme/presets';
import { renderUi } from '@/test/renderUi';
import { chooseWallMode } from './useWallMode';

function wallRoot(container: HTMLElement): HTMLElement {
  const root = container.querySelector<HTMLElement>('[data-wall]');
  if (root === null) throw new Error('no wall root');
  return root;
}

function setViewport(width: number, height: number) {
  vi.stubGlobal('innerWidth', width);
  vi.stubGlobal('innerHeight', height);
}

describe('chooseWallMode', () => {
  it.each([
    // The wall: 2560 x 1440, and anything else wide and big.
    [2560, 1440, 'canvas'],
    [1920, 1080, 'canvas'],
    [1900, 1200, 'canvas'],
    // Too narrow, however wide its shape.
    [1899, 1000, 'stack'],
    [1440, 900, 'stack'],
    [390, 844, 'stack'],
    // Wide enough but too tall a shape: a big monitor turned on its side.
    [1920, 1300, 'stack'],
    [2160, 3840, 'stack'],
  ] as const)('picks for a %s by %s screen: %s', (width, height, mode) => {
    expect(chooseWallMode({ layoutMode: 'auto', query: null, width, height })).toBe(mode);
  });

  it("follows the device's own setting before anything else", () => {
    expect(
      chooseWallMode({ layoutMode: 'stack', query: 'canvas', width: 2560, height: 1440 }),
    ).toBe('stack');
    expect(chooseWallMode({ layoutMode: 'canvas', query: null, width: 390, height: 844 })).toBe(
      'canvas',
    );
  });

  it('follows ?layout= on a device left on auto', () => {
    expect(chooseWallMode({ layoutMode: 'auto', query: 'stack', width: 2560, height: 1440 })).toBe(
      'stack',
    );
    expect(chooseWallMode({ layoutMode: 'auto', query: 'canvas', width: 390, height: 844 })).toBe(
      'canvas',
    );
  });

  it('ignores a ?layout= it does not know', () => {
    expect(chooseWallMode({ layoutMode: 'auto', query: 'wide', width: 390, height: 844 })).toBe(
      'stack',
    );
  });
});

describe('WallCanvas', () => {
  it('is the canvas on the wall, scaled to fit the screen', () => {
    setViewport(1280, 720);
    const { container } = renderUi(<p>Today</p>, { wallMode: 'canvas' });
    const root = wallRoot(container);
    expect(root).toHaveAttribute('data-wall-mode', 'canvas');
    expect(root.firstElementChild).toHaveStyle({
      transform: 'translate(-50%, -50%) scale(0.5)',
    });
    expect(screen.getByText('Today')).toBeInTheDocument();
  });

  it('fits the height when the screen is the wider shape', () => {
    setViewport(2560, 720);
    const { container } = renderUi(<p>Today</p>, { wallMode: 'canvas' });
    expect(wallRoot(container).firstElementChild).toHaveStyle({
      transform: 'translate(-50%, -50%) scale(0.5)',
    });
  });

  it('is stacked on a phone, with nothing scaled', () => {
    setViewport(390, 844);
    const { container } = renderUi(<p>Today</p>, { wallMode: 'stack' });
    const root = wallRoot(container);
    expect(root).toHaveAttribute('data-wall-mode', 'stack');
    expect((root.firstElementChild as HTMLElement).style.transform).toBe('');
  });

  it("carries the scheme and the theme's colours", () => {
    const { container } = renderUi(<p>Today</p>, {
      session: { colorScheme: 'dark' },
      wallTheme: { ...everydayTheme, accent: '#ffd0e1', ground: '#fff0f5' },
    });
    const root = wallRoot(container);
    expect(root).toHaveAttribute('data-scheme', 'dark');
    expect(root.style.getPropertyValue('--hd-accent')).toBe('#ffd0e1');
    // The ground stays dark in the dark scheme whatever the theme says.
    expect(root.style.getPropertyValue('--hd-ground')).toBe('');
    expect(root.style.getPropertyValue('--hd-shadow')).toBe('#000000');
  });

  it('is light by default', () => {
    const { container } = renderUi(<p>Today</p>);
    const root = wallRoot(container);
    expect(root).toHaveAttribute('data-scheme', 'light');
    expect(root.style.getPropertyValue('--hd-ground')).toBe('#f2f0fa');
  });
});
