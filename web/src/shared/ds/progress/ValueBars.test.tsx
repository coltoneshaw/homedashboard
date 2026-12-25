import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { barHeights, drawnValues } from './valueBarHeights';
import { ValueBars } from './ValueBars';

describe('ValueBars', () => {
  it.each([
    { name: 'a climb', values: [225, 230, 235, 240, 245], heights: [50, 62.5, 75, 87.5, 100] },
    { name: 'one value', values: [245], heights: [100] },
    { name: 'equal values', values: [100, 100, 100], heights: [100, 100, 100] },
    { name: 'a zero among others', values: [0, 50, 100], heights: [0, 50, 100] },
    { name: 'all zero', values: [0, 0], heights: [0, 0] },
    { name: 'a drop', values: [100, 80], heights: [100, 50] },
    { name: 'a smallest under half the tallest', values: [10, 100], heights: [10, 100] },
    { name: 'a negative as zero', values: [-5, 50, 100], heights: [0, 50, 100] },
    { name: 'no values', values: [], heights: [] },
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

  it.each([
    { name: 'NaN', values: [NaN, 240, 245], drawn: [240, 245] },
    { name: 'an infinity', values: [240, Infinity], drawn: [240] },
    { name: 'only NaN', values: [NaN], drawn: [] },
  ])('leaves out $name', ({ values, drawn }) => {
    expect(drawnValues(values)).toEqual(drawn);
    const heights = barHeights(drawnValues(values));
    expect(heights.every((height) => Number.isFinite(height))).toBe(true);
  });

  it('never says or draws a value that is not a number', () => {
    const { container } = renderUi(
      <ValueBars values={[NaN, 240, 245]} label="Squat, last five" unit="pounds" />,
    );
    expect(screen.getByRole('img', { name: 'Squat, last five: 240, 245 pounds' })).toBeVisible();
    const styles = [...container.querySelectorAll('[style]')].map((node) =>
      node.getAttribute('style'),
    );
    expect(styles.join(' ')).not.toContain('NaN');
  });

  it.each([{ values: [] as number[] }, { values: [NaN] }])(
    'draws nothing for $values',
    ({ values }) => {
      renderUi(<ValueBars values={values} label="Squat, last five" unit="pounds" />);
      expect(screen.queryByRole('img')).toBeNull();
    },
  );

  it('draws nothing for no values', () => {
    renderUi(<ValueBars values={[]} label="Squat, last five" unit="pounds" />);
    expect(screen.queryByRole('img')).toBeNull();
  });
});

describe('ValueBars words and marks', () => {
  const months = ['Jul', 'Aug', 'Sep'];
  const amounts = [undefined, '$820', '$750'];

  it('writes a word under each bar and an amount over the ones that matter', () => {
    const { container } = renderUi(
      <ValueBars
        values={[400, 820, 750]}
        label="Saved"
        unit="dollars"
        labels={months}
        marks={amounts}
      />,
    );
    const words = [...container.querySelectorAll('[class*="word"]')].map(
      (each) => each.textContent,
    );
    const marks = [...container.querySelectorAll('[class*="mark"]')].map(
      (each) => each.textContent,
    );
    expect(words).toEqual(months);
    expect(marks).toEqual(['', '$820', '$750']);
  });

  it('says each value with its word once, through the chart label', () => {
    renderUi(
      <ValueBars values={[400, 820]} label="Saved" unit="dollars" labels={['Jul', 'Aug']} />,
    );
    expect(screen.getByRole('img', { name: 'Saved: Jul 400, Aug 820 dollars' })).toBeVisible();
  });

  it('draws no row of words or marks when there are none', () => {
    const { container } = renderUi(<ValueBars values={[400, 820]} label="Saved" unit="dollars" />);
    expect(container.querySelector('[class*="word"]')).toBeNull();
    expect(container.querySelector('[class*="mark"]')).toBeNull();
  });

  it('keeps a word with its bar when a value is left out', () => {
    const { container } = renderUi(
      <ValueBars values={[400, NaN, 750]} label="Saved" unit="dollars" labels={months} />,
    );
    const words = [...container.querySelectorAll('[class*="word"]')].map(
      (each) => each.textContent,
    );
    expect(words).toEqual(['Jul', 'Sep']);
  });

  it('leaves the amounts out while numbers are hidden, and keeps the words', () => {
    const { container } = renderUi(
      <NumbersHiddenContext value={true}>
        <ValueBars
          values={[400, 820]}
          label="Saved"
          unit="dollars"
          labels={['Jul', 'Aug']}
          marks={[undefined, '$820']}
        />
      </NumbersHiddenContext>,
    );
    expect(container.querySelector('[class*="mark"]')).toBeNull();
    expect(container.querySelectorAll('[class*="word"]')).toHaveLength(2);
    expect(screen.queryByText('$820')).toBeNull();
  });

  // A kind whose text is wider than its column goes whole: all its words or
  // all its amounts, never some, never clipped. The spoken label keeps all.
  describe('when they do not fit', () => {
    afterEach(() => {
      vi.restoreAllMocks();
    });

    it.each([
      { name: 'nothing is cut', cut: '', words: 3, marks: 3 },
      { name: 'one word is cut', cut: 'Sep', words: 0, marks: 3 },
      { name: 'one amount is cut', cut: '$750', words: 3, marks: 0 },
    ])('$name: $words words and $marks amounts stay', ({ cut, words, marks }) => {
      vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function (
        this: HTMLElement,
      ) {
        return cut !== '' && this.textContent === cut ? 90 : 10;
      });
      vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(40);
      const { container } = renderUi(
        <ValueBars
          values={[400, 820, 750]}
          label="Saved"
          unit="dollars"
          labels={['Jul', 'Aug', 'Sep']}
          marks={['$400', '$820', '$750']}
        />,
      );
      expect(container.querySelectorAll('[data-kind="word"]')).toHaveLength(words);
      expect(container.querySelectorAll('[data-kind="mark"]')).toHaveLength(marks);
      expect(
        screen.getByRole('img', { name: 'Saved: Jul 400, Aug 820, Sep 750 dollars' }),
      ).toBeVisible();
    });
  });

  it.each([
    { name: "one bar keeps a bar's width", values: [245], isLone: true },
    { name: 'two bars share the row', values: [240, 245], isLone: false },
  ])('$name', ({ values, isLone }) => {
    renderUi(<ValueBars values={values} label="Squat" unit="pounds" />);
    expect(screen.getByRole('img', { name: /^Squat/ }).dataset['lone'] !== undefined).toBe(isLone);
  });
});
