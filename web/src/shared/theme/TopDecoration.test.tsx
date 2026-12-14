import { describe, expect, it } from 'vitest';
import { seedPeople } from '@/test/fixtures';
import { renderUi } from '@/test/renderUi';
import { TopDecoration } from './TopDecoration';
import { everydayTheme } from './presets';
import type { WallTheme } from './themeContext';

function themed(decoration: WallTheme['decoration'], decorationPalette: string[] = []): WallTheme {
  return { ...everydayTheme, decoration, decorationPalette };
}

function strip(container: HTMLElement): SVGElement {
  const svg = container.querySelector<SVGElement>('svg[data-decoration]');
  if (svg === null) throw new Error('no decoration drawn');
  return svg;
}

function fills(svg: SVGElement, selector: string): (string | null)[] {
  return [...svg.querySelectorAll(selector)].map((shape) => shape.getAttribute('fill'));
}

describe('TopDecoration', () => {
  it('draws nothing on an everyday day', () => {
    const { container } = renderUi(<TopDecoration />);
    expect(container.querySelector('svg[data-decoration]')).not.toBeInTheDocument();
  });

  it('strings 32 lights on a wire, in the palette in turn', () => {
    const { container } = renderUi(<TopDecoration />, {
      wallTheme: themed('lights', ['#e03131', '#2f9e44', '#ffe37a']),
    });
    const svg = strip(container);
    expect(svg).toHaveAttribute('viewBox', '0 0 2560 44');
    expect(svg).toHaveAttribute('aria-hidden', 'true');
    expect(svg).toHaveAttribute('preserveAspectRatio', 'xMidYMin slice');

    const bulbs = svg.querySelectorAll('ellipse');
    expect(bulbs).toHaveLength(32);
    expect(bulbs[0]).toHaveAttribute('cx', '40');
    expect(bulbs[1]).toHaveAttribute('cx', '120');
    expect(bulbs[31]).toHaveAttribute('cx', '2520');
    expect(fills(svg, 'ellipse').slice(0, 4)).toEqual(['#e03131', '#2f9e44', '#ffe37a', '#e03131']);

    const wire = svg.querySelector('path');
    expect(wire?.getAttribute('d')?.startsWith('M0 10 Q 40 34 80 10 Q 120 34 160 10')).toBe(true);
    expect(wire).toHaveAttribute('fill', 'none');
    expect(bulbs[0]).toHaveAttribute('stroke', '#1d1d27');
    expect(bulbs[0]).toHaveAttribute('stroke-width', '2');
  });

  it('draws 20 hearts in two alternating sizes', () => {
    const { container } = renderUi(<TopDecoration />, {
      wallTheme: themed('hearts', ['#ff8fb1']),
    });
    const hearts = strip(container).querySelectorAll('path');
    expect(hearts).toHaveLength(20);
    expect(hearts[0]).toHaveAttribute('transform', 'translate(64 8) scale(1.2)');
    expect(hearts[1]).toHaveAttribute('transform', 'translate(192 14) scale(0.9)');
    expect(hearts[2]).toHaveAttribute('transform', 'translate(320 8) scale(1.2)');
  });

  it('draws 20 eggs, tilted -12, 10 and 0 degrees in turn', () => {
    const { container } = renderUi(<TopDecoration />, {
      wallTheme: themed('eggs', ['#b2f2bb']),
    });
    const eggs = strip(container).querySelectorAll('ellipse');
    expect(eggs).toHaveLength(20);
    expect([...eggs].slice(0, 4).map((egg) => egg.getAttribute('transform'))).toEqual([
      'rotate(-12 64 22)',
      'rotate(10 192 22)',
      'rotate(0 320 22)',
      'rotate(-12 448 22)',
    ]);
  });

  it('hangs 32 bunting triangles from a line', () => {
    const { container } = renderUi(<TopDecoration />, {
      wallTheme: themed('bunting', ['#9ec9ff', '#ffb3d4']),
    });
    const paths = strip(container).querySelectorAll('path');
    expect(paths).toHaveLength(33);
    expect(paths[0]).toHaveAttribute('d', 'M0 6 H2560');
    expect(paths[1]).toHaveAttribute('d', 'M10 6 L70 6 L40 38 Z');
    expect(paths[2]).toHaveAttribute('d', 'M90 6 L150 6 L120 38 Z');
    expect(paths[32]).toHaveAttribute('d', 'M2490 6 L2550 6 L2520 38 Z');
  });

  it("uses the people's colours and then the accent when the theme has no palette", () => {
    const { container } = renderUi(
      <TopDecoration peopleColors={seedPeople.map((person) => person.color)} />,
      { wallTheme: themed('bunting') },
    );
    expect(fills(strip(container), 'path').slice(1, 7)).toEqual([
      '#9ec9ff',
      '#ffb3d4',
      '#9be7b8',
      '#cbb8ff',
      '#ffe37a',
      '#9ec9ff',
    ]);
  });
});
