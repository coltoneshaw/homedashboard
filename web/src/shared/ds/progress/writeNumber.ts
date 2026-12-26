/**
What a number counts, and how it is written: its word for one and for many,
and how many decimals it may show. A percent and money are written with
their sign and need no word.
*/
export type NumberUnit =
  | { kind: 'count'; one: string; many: string; decimals?: number }
  | { kind: 'percent' }
  | { kind: 'money' };

/**
A number to write: the value, what it is out of if anything, its unit and
the words after it ("this week", "of the limit used").
*/
export interface NumberToWrite {
  value: number;
  of?: number;
  unit: NumberUnit;
  words?: string;
}

/**
A number as a tile draws it: the figure, and the words under or beside it.
*/
export interface WrittenNumber {
  big: string;
  small: string;
}

function figure(value: number, decimals: number): string {
  return new Intl.NumberFormat('en-US', { maximumFractionDigits: decimals }).format(value);
}

function money(value: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: Number.isSafeInteger(value) ? 0 : 2,
  }).format(value);
}

function joined(...parts: readonly (string | undefined)[]): string {
  return parts.filter((part) => part !== undefined && part !== '').join(' ');
}

/**
The one way every followed number is written, so "1 job", "3.2 mi" and
"$40" read the same on every tile. The unit's word follows the number it
counts: "of 1 job", "5 jobs". Decimals are at most the unit's, and trailing
zeros are dropped.
*/
export function writeNumber({ value, of, unit, words }: NumberToWrite): WrittenNumber {
  switch (unit.kind) {
    case 'percent': {
      return { big: `${figure(value, 0)}%`, small: words ?? '' };
    }
    case 'money': {
      return {
        big: money(value),
        small: joined(of === undefined ? undefined : `of ${money(of)}`, words),
      };
    }
    case 'count': {
      const decimals = unit.decimals ?? 0;
      const word = (count: number) => (count === 1 ? unit.one : unit.many);
      if (of === undefined) {
        return { big: figure(value, decimals), small: joined(word(value), words) };
      }
      return {
        big: figure(value, decimals),
        small: joined(`of ${figure(of, decimals)} ${word(of)}`, words),
      };
    }
  }
}
