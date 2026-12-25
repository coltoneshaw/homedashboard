import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { Barbell } from './Barbell';

const platesOf = () =>
  [...screen.getByRole('img').querySelectorAll<HTMLElement>('[style*="--plate-height"]')].map(
    (plate) => plate.style.getPropertyValue('--plate-height'),
  );

describe('Barbell', () => {
  it.each([
    {
      name: 'pounds',
      plates: [45, 10, 5, 2.5],
      bar: 45,
      unit: 'lb',
      tallest: 45,
      spoken: 'Each side 45, 10, 5 and 2.5 lb on a 45 lb bar',
      words: '45 · 10 · 5 · 2.5 each side · bar 45',
    },
    {
      name: 'kilograms',
      plates: [20, 1.25],
      bar: 20,
      unit: 'kg',
      tallest: 20,
      spoken: 'Each side 20 and 1.25 kg on a 20 kg bar',
      words: '20 · 1.25 each side · bar 20',
    },
    {
      name: 'one plate',
      plates: [25],
      bar: 45,
      unit: 'lb',
      tallest: 45,
      spoken: 'Each side 25 lb on a 45 lb bar',
      words: '25 each side · bar 45',
    },
    {
      name: 'the bar alone',
      plates: [],
      bar: 45,
      unit: 'lb',
      tallest: 45,
      spoken: 'The bar alone, 45 lb',
      words: 'The bar alone, 45 lb',
    },
  ])('says and writes what is on it: $name', ({ plates, bar, unit, tallest, spoken, words }) => {
    renderUi(<Barbell plates={plates} bar={bar} unit={unit} tallest={tallest} />);
    expect(screen.getByRole('img', { name: spoken })).toBeVisible();
    expect(screen.getByText(words)).toBeVisible();
  });

  it('draws each side mirrored, heaviest by the collar, as tall as its share', () => {
    renderUi(<Barbell plates={[45, 25, 2.5]} bar={45} unit="lb" tallest={45} />);
    // A plate is never shorter than a quarter of the tallest.
    const mid = `${String((25 / 45) * 100)}%`;
    expect(platesOf()).toEqual(['25%', mid, '100%', '100%', mid, '25%']);
  });

  it('keeps the drawing and drops the weights while numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value>
        <Barbell plates={[45]} bar={45} unit="lb" tallest={45} />
      </NumbersHiddenContext>,
    );
    expect(screen.getByRole('img', { name: 'A loaded bar' })).toBeVisible();
    expect(screen.queryByText(/each side/)).not.toBeInTheDocument();
    expect(platesOf()).toHaveLength(2);
  });
});
