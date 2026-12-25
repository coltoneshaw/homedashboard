import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { Barbell } from './Barbell';

const platesOf = () =>
  [...screen.getByRole('img').querySelectorAll<SVGGElement>('[data-plate]')].map((plate) => ({
    weight: plate.dataset['plate'],
    number: plate.textContent,
    face: plate.querySelector('rect')?.getAttribute('fill'),
  }));

describe('Barbell', () => {
  it.each([
    {
      name: 'pounds',
      plates: [45, 10, 5, 2.5],
      bar: 45,
      unit: 'lb',
      spoken: 'Each side 45, 10, 5 and 2.5 lb on a 45 lb bar',
      words: '45 · 10 · 5 · 2.5 each side · bar 45',
    },
    {
      name: 'kilograms',
      plates: [20, 1.25],
      bar: 20,
      unit: 'kg',
      spoken: 'Each side 20 and 1.25 kg on a 20 kg bar',
      words: '20 · 1.25 each side · bar 20',
    },
    {
      name: 'one plate',
      plates: [25],
      bar: 45,
      unit: 'lb',
      spoken: 'Each side 25 lb on a 45 lb bar',
      words: '25 each side · bar 45',
    },
    {
      name: 'the bar alone',
      plates: [],
      bar: 45,
      unit: 'lb',
      spoken: 'The bar alone, 45 lb',
      words: 'The bar alone, 45 lb',
    },
  ])('says and writes what is on it: $name', ({ plates, bar, unit, spoken, words }) => {
    renderUi(<Barbell plates={plates} bar={bar} unit={unit} />);
    expect(screen.getByRole('img', { name: spoken })).toBeVisible();
    expect(screen.getByText(words)).toBeVisible();
  });

  it.each([
    { unit: 'lb', plates: [45, 10, 2.5], faces: ['#2f6fde', '#f7f7fa', '#5c5a6b'] },
    { unit: 'kg', plates: [25, 20, 1.25], faces: ['#e0443a', '#2f6fde', '#c9c7d4'] },
  ])(
    'draws one side, each plate painted by weight with its number: $unit',
    ({ unit, plates, faces }) => {
      renderUi(<Barbell plates={plates} bar={20} unit={unit} />);
      expect(platesOf()).toEqual(
        plates.map((plate, at) => ({
          weight: String(plate),
          number: String(plate),
          face: faces[at],
        })),
      );
      expect(screen.getByText('20 bar')).toBeInTheDocument();
    },
  );

  it('keeps the drawing and drops every number while numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value>
        <Barbell plates={[45]} bar={45} unit="lb" />
      </NumbersHiddenContext>,
    );
    expect(screen.getByRole('img', { name: 'A loaded bar' })).toBeVisible();
    expect(screen.queryByText(/each side/)).not.toBeInTheDocument();
    expect(platesOf()).toEqual([{ weight: '45', number: '', face: '#2f6fde' }]);
    expect(screen.queryByText('45 bar')).not.toBeInTheDocument();
  });
});
