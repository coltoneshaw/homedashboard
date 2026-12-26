import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PaceBar } from './PaceBar';

describe('PaceBar weight', () => {
  it.each([
    [undefined, 'thin'],
    ['thin', 'thin'],
    ['thick', 'thick'],
  ] as const)('draws weight %s as %s', (weight, drawn) => {
    const { container } = renderUi(
      <PaceBar value={40} pace={60} label="Used" {...(weight ? { weight } : {})} />,
    );
    expect(container.querySelector('[data-weight]')).toHaveAttribute('data-weight', drawn);
  });
});

describe('PaceBar band', () => {
  it.each([
    ['a value inside the scale', 40, 100, '40%'],
    ['a value past the scale', 130, 100, '100%'],
    ['a scale other than 100', 60, 120, '50%'],
  ])('fills %s', (_name, value, scale, width) => {
    const { getByRole } = renderUi(
      <PaceBar weight="band" value={value} scale={scale} label="Budget used" />,
    );
    const fill = getByRole('img', { name: 'Budget used' }).firstElementChild;
    expect(fill?.getAttribute('style')).toContain(`--band-width: ${width}`);
  });

  it.each([
    ['plain', { at: 50 }, 100, 'plain', '50%'],
    ['active', { at: 30, tone: 'active' }, 100, 'active', '30%'],
    ['attention on a scale of 120', { at: 60, tone: 'attention' }, 120, 'attention', '50%'],
  ] as const)('draws a %s mark', (_name, mark, scale, tone, left) => {
    const { container } = renderUi(
      <PaceBar weight="band" value={40} scale={scale} marks={[mark]} label="Used" />,
    );
    const drawn = container.querySelector('[data-tone]');
    expect(drawn).toHaveAttribute('data-tone', tone);
    expect(drawn?.getAttribute('style')).toContain(`--mark-left: ${left}`);
  });

  it.each([
    [undefined, 'fill'],
    ['active', 'active'],
  ] as const)('draws track %s as %s', (track, drawn) => {
    const { getByRole } = renderUi(
      <PaceBar weight="band" value={40} label="Used" {...(track ? { track } : {})} />,
    );
    expect(getByRole('img', { name: 'Used' })).toHaveAttribute('data-track', drawn);
  });
});

describe('PaceBar band color', () => {
  it.each([
    ['a theme key', 'coral', 'var(--mantine-color-coral-filled)'],
    ['a CSS value', 'var(--wall-active)', 'var(--wall-active)'],
  ])('reads %s', (_name, color, fill) => {
    const { getByRole } = renderUi(<PaceBar weight="band" value={40} color={color} label="Used" />);
    expect(getByRole('img', { name: 'Used' }).getAttribute('style')).toContain(
      `--band-fill: ${fill}`,
    );
  });
});
