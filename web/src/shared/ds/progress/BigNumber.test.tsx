import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { BigNumber } from './BigNumber';

describe('BigNumber layout', () => {
  it.each([
    ['the default', {}, 'inline'],
    ['stacked', { stacked: true }, 'stacked'],
    ['beside', { layout: 'beside' }, 'beside'],
    ['beside and compact', { layout: 'beside', isCompact: true }, 'beside'],
  ] as const)('draws %s', (_name, setting, drawn) => {
    const { container, getByText } = renderUi(<BigNumber big="71%" small="used" {...setting} />);
    const layouts = [...container.querySelectorAll<HTMLElement>('[data-layout]')].map(
      (node) => node.dataset['layout'],
    );
    expect(layouts).toContain(drawn);
    expect(getByText('71%')).toBeInTheDocument();
    expect(getByText('used')).toBeInTheDocument();
  });

  it.each([
    [false, false],
    [true, true],
  ])('marks a beside number compact: %s', (isCompact, isMarked) => {
    const { getByText } = renderUi(
      <BigNumber big="12" small="days to go" layout="beside" isCompact={isCompact} />,
    );
    expect('compact' in (getByText('12').parentElement?.dataset ?? {})).toBe(isMarked);
  });
});

describe('BigNumber hides with the screen', () => {
  it.each([
    ['inline', {}],
    ['beside', { layout: 'beside' }],
  ] as const)('hides a %s number when the eye is on', (_name, setting) => {
    const { getByRole, queryByText } = renderUi(
      <NumbersHiddenContext value={true}>
        <BigNumber big="71%" small="used" {...setting} />
      </NumbersHiddenContext>,
    );
    expect(getByRole('img', { name: 'Hidden' })).toBeInTheDocument();
    expect(queryByText('71%')).not.toBeInTheDocument();
  });

  it.each([
    [true, true],
    [false, false],
  ])('a beside number with isAmount %s is hidden: %s', (isAmount, isHidden) => {
    const { queryByRole, queryByText } = renderUi(
      <NumbersHiddenContext value={true}>
        <BigNumber big="71%" small="used" layout="beside" isAmount={isAmount} />
      </NumbersHiddenContext>,
    );
    expect(queryByRole('img', { name: 'Hidden' }) !== null).toBe(isHidden);
    expect(queryByText('71%') !== null).toBe(!isHidden);
  });
});
