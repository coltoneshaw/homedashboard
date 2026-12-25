import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { DotLine } from './DotLine';

const lb = (value: number) => `${String(value)} lb`;
const daysOf = (count: number) =>
  Array.from({ length: count }, (_, place) => ({
    on: `2026-12-${String(place + 10).padStart(2, '0')}`,
    value: 200 + place * 5,
  }));

describe('DotLine', () => {
  it.each([
    {
      name: 'no values',
      count: 0,
      spoken: 'Squat: next 250 lb',
      words: ['250 lb', 'Next'],
      first: null,
    },
    {
      name: 'one value',
      count: 1,
      spoken: 'Squat: 200 lb once, next 250 lb',
      words: ['200 lb', '250 lb'],
      first: 'Dec 10',
    },
    {
      name: 'eight values',
      count: 8,
      spoken: 'Squat: 8 times, from 200 lb to 235 lb, next 250 lb',
      words: ['230 lb', '235 lb', '250 lb'],
      first: 'Dec 10',
    },
    {
      name: 'more than eight drops the oldest',
      count: 10,
      spoken: 'Squat: 8 times, from 210 lb to 245 lb, next 250 lb',
      words: ['240 lb', '245 lb', '250 lb'],
      first: 'Dec 12',
    },
  ])('$name', ({ count, spoken, words, first }) => {
    renderUi(<DotLine values={daysOf(count)} next={250} format={lb} label="Squat" />);
    const line = screen.getByRole('img', { name: spoken });
    for (const word of words) expect(line).toHaveTextContent(word);
    if (first) expect(line).toHaveTextContent(first);
  });

  it('with numbers hidden keeps the dots and drops the words', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <DotLine values={daysOf(3)} next={250} format={lb} label="Squat" />
      </NumbersHiddenContext>,
    );
    const line = screen.getByRole('img', { name: 'Squat: a line of dots' });
    expect(line).not.toHaveTextContent('lb');
    expect(line).not.toHaveTextContent('Next');
  });
});
