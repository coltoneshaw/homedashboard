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
