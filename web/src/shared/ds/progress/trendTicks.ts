/**
What an axis label is when numbers are hidden: a mark, never a figure.
*/
export const HIDDEN_TICK = '\u{25AA}\u{25AA}\u{25AA}';

/**
The words for one mark up the side of a chart: the caller's own, or a mark while the wall hides its numbers.
*/
export function tickWords(write: (percent: number) => string, isHidden: boolean) {
  return (percent: number) => (isHidden ? HIDDEN_TICK : write(percent));
}
