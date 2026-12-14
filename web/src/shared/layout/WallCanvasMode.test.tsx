import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WallCanvas } from './WallCanvas';

/**
`renderUi` forces a mode on the canvas it wraps things in; the one rendered
here inside it chooses for itself, the way the real layout's does.
*/
function innerWall(container: HTMLElement): HTMLElement | null {
  return container.querySelector<HTMLElement>(':scope [data-wall] [data-wall]');
}

function chosenMode(container: HTMLElement): string | undefined {
  return innerWall(container)?.dataset['wallMode'];
}

function setViewport(width: number, height: number) {
  vi.stubGlobal('innerWidth', width);
  vi.stubGlobal('innerHeight', height);
}

describe('WallCanvas choosing its own mode', () => {
  it('is the canvas on a wall-sized screen', () => {
    setViewport(2560, 1440);
    const { container } = renderUi(<WallCanvas>Today</WallCanvas>);
    expect(chosenMode(container)).toBe('canvas');
  });

  it('is stacked on a phone', () => {
    setViewport(390, 844);
    const { container } = renderUi(<WallCanvas>Today</WallCanvas>);
    expect(chosenMode(container)).toBe('stack');
  });

  it('follows ?layout= in the address', () => {
    setViewport(2560, 1440);
    const { container } = renderUi(<WallCanvas>Today</WallCanvas>, { route: '/?layout=stack' });
    expect(chosenMode(container)).toBe('stack');
  });

  it("follows the device's setting over the address", () => {
    setViewport(390, 844);
    const { container } = renderUi(<WallCanvas>Today</WallCanvas>, {
      route: '/?layout=stack',
      session: { layoutMode: 'canvas' },
    });
    expect(chosenMode(container)).toBe('canvas');
  });

  it('draws the decoration and the dock it is given around the page', () => {
    const { container } = renderUi(
      <WallCanvas mode="canvas" decoration={<i>lights</i>} dock={<nav>dock</nav>}>
        Today
      </WallCanvas>,
    );
    const frame = innerWall(container)?.firstElementChild;
    expect([...(frame?.children ?? [])].map((child) => child.textContent)).toEqual([
      'lights',
      'Today',
      'dock',
    ]);
  });
});
