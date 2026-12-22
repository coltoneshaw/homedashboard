/**
A value in whole thousandths, as text and back: the web twin of the server's
`internal/quantity`. One tick is 1000 and 3.2 miles is 3200.

Both ways work in integers, so nothing is rounded by a float on the way. The
text has no unit, no currency sign and no separator; whoever shows it adds
those. A module never divides by 1000 by hand.

The server's test and this file's read the same table
(`internal/quantity/testdata/cases.json`), so the two cannot drift.
*/

/**
How many decimal places a value in thousandths holds.
*/
const PLACES = 3;

/**
An optional minus, digits, and optionally a point with digits after it. Nothing else.
*/
const NUMBER = /^(-?)([0-9]+)(?:\.([0-9]+))?$/;

/**
`decimals` as a whole number of places from 0 to 3.
*/
function placesOf(decimals: number): number {
  return Math.min(Math.max(Math.trunc(decimals), 0), PLACES);
}

/**
Thousandths as text with exactly `decimals` places (0 to 3), half away from zero.
*/
export function formatQuantity(milli: number, decimals: number): string {
  const places = placesOf(decimals);
  // What one unit of the last place kept is, in thousandths.
  const drop = 10 ** (PLACES - places);
  const size = Math.abs(milli);
  const rest = size % drop;
  // Exact: what is divided is a multiple of what divides it.
  let kept = (size - rest) / drop;
  if (rest * 2 >= drop) {
    kept += 1;
  }
  const keep = 10 ** places;
  const fraction = kept % keep;
  let text = String((kept - fraction) / keep);
  if (places > 0) {
    text += `.${String(fraction).padStart(places, '0')}`;
  }
  // A value that rounds to nothing has no minus.
  if (kept === 0) {
    return text;
  }
  return milli < 0 ? `-${text}` : text;
}

/**
Typed text as thousandths, or undefined when it is not a number with at most `decimals` places.
*/
export function parseQuantity(text: string, decimals: number): number | undefined {
  const match = NUMBER.exec(text);
  if (match === null) {
    return undefined;
  }
  const [, minus = '', whole = '', fraction = ''] = match;
  if (fraction.length > placesOf(decimals)) {
    return undefined;
  }
  // The digits with the point taken out and the places filled are the
  // thousandths: no arithmetic, so nothing to round.
  const size = Number(whole + fraction.padEnd(PLACES, '0'));
  if (!Number.isSafeInteger(size)) {
    return undefined;
  }
  // Not `-size` for nothing: that is a negative zero.
  return minus === '' || size === 0 ? size : -size;
}
