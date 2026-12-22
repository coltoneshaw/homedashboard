/* eslint-disable react-refresh/only-export-components -- the formatters and the part that draws them through Figure stay in one file, as the figures test needs */
import type { MoneyAmounts } from '@/lib/wire';
import { Figure } from '@/shared/ds';

const dollars = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
});

/**
Whole cents as dollars: 124600 is "$1,246".
*/
export function formatCents(cents: number): string {
  return dollars.format(Math.round(cents / 100));
}

/**
"$1,246 of $1,600" for what a limit spent, or what a pot holds against its
target. Undefined when the reader was sent no amounts: the tile then keeps to
shares.
*/
export function amountWords(amounts: MoneyAmounts | undefined): string | undefined {
  if (amounts === undefined) return undefined;
  if (amounts.spentCents !== undefined && amounts.limitCents !== undefined) {
    return `${formatCents(amounts.spentCents)} of ${formatCents(amounts.limitCents)}`;
  }
  if (amounts.savedCents !== undefined) {
    return amounts.targetCents === undefined
      ? formatCents(amounts.savedCents)
      : `${formatCents(amounts.savedCents)} of ${formatCents(amounts.targetCents)}`;
  }
  return undefined;
}

/**
Whole cents drawn as dollars through `Figure`, so the eye at the top of the
wall hides them with the screen's other numbers.
*/
export function Cents({ cents }: { cents: number }) {
  return <Figure value={formatCents(cents)} />;
}
