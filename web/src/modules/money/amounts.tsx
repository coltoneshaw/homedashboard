/* eslint-disable react-refresh/only-export-components -- the formatters and the part that draws them through Figure stay in one file, as the figures test needs */
import { formatDollars } from '@/lib/money';
import type { MoneyAmounts } from '@/lib/wire';
import { Figure } from '@/shared/ds';

/**
Whole cents as dollars: 124600 is "$1,246".
*/
export function formatCents(cents: number): string {
  return formatDollars(Math.round(cents / 100));
}

/**
What a limit spent, against the limit: whole dollars, with the cents only when
the two would read the same and are not, so "$150.20" of "$150" is plainly over.
*/
export function formatSpent(spentCents: number, limitCents: number): string {
  const isSameDollars = Math.round(spentCents / 100) === Math.round(limitCents / 100);
  return isSameDollars && spentCents !== limitCents
    ? formatDollars(spentCents / 100, { cents: true })
    : formatCents(spentCents);
}

/**
Whole cents as a short figure for a narrow place: 124600 is "$1,246" and 1291300
is "$12.9k". Under a thousand it is the same as formatCents.
*/
export function formatCentsShort(cents: number): string {
  const dollars = Math.round(cents / 100);
  return dollars < 1000
    ? formatDollars(dollars)
    : `${formatDollars(0).replace(/\d.*$/, '')}${Math.round(dollars / 100) / 10}k`;
}

/**
"$1,246 of $1,600" for what a limit spent, or what a pot holds against its
target. Undefined when the reader was sent no amounts: the tile then keeps to
shares.
*/
export function amountWords(amounts: MoneyAmounts | undefined): string | undefined {
  if (amounts === undefined) return undefined;
  if (amounts.spentCents !== undefined && amounts.limitCents !== undefined) {
    return `${formatSpent(amounts.spentCents, amounts.limitCents)} of ${formatCents(amounts.limitCents)}`;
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
