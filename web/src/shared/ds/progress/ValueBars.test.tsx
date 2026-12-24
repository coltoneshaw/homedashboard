import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { barHeights } from './valueBarHeights';
import { ValueBars } from './ValueBars';

describe('ValueBars', () => {
  it.each([
    { name: 'a climb', values: [225, 230, 235, 240, 245], heights: [50, 62.5, 75, 87.5, 100] },
    { name: 'one value', values: [245], heights: [100] },
    { name: 'equal values', values: [100, 100, 100], heights: [100, 100, 100] },
    { name: 'a zero among others', values: [0, 50, 100], heights: [0, 50, 100] },
    { name: 'all zero', values: [0, 0], heights: [0, 0] },
    { name: 'a drop', values: [100, 80], heights: [100, 50] },
  ])('stands $name', ({ values, heights }) => {
    expect(barHeights(values)).toEqual(heights);
  });

  it.each([
    {
      name: 'the values in one sentence',
      values: [225, 230, 235, 240, 245],
      said: 'Squat, last five: 225, 230, 235, 240, 245 pounds',
    },
    { name: 'a single value', values: [245], said: 'Squat, last five: 245 pounds' },
    { name: 'formatted values', values: [242.5], said: 'Squat, last five: 242.5 pounds' },
  ])('tells a screen reader $name', ({ values, said }) => {
    renderUi(
      <ValueBars
        values={values}
        label="Squat, last five"
        unit="pounds"
        format={(value) => (Number.isSafeInteger(value) ? String(value) : value.toFixed(1))}
      />,
    );
    expect(screen.getByRole('img', { name: said })).toBeVisible();
  });

  it('says only what the bars are when numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <ValueBars values={[225, 245]} label="Squat, last five" unit="pounds" />
      </NumbersHiddenContext>,
    );
    expect(screen.getByRole('img', { name: 'Squat, last five' })).toBeVisible();
  });

  it('draws nothing for no values', () => {
    renderUi(<ValueBars values={[]} label="Squat, last five" unit="pounds" />);
    expect(screen.queryByRole('img')).toBeNull();
  });
});
