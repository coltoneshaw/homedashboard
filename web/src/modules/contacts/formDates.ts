import type { PeopleDateInput } from '@/lib/wire';

export type DateRow = Record<'kind' | 'label' | 'month' | 'day' | 'year', string>;

const kinds = new Set<string>(['birthday', 'anniversary', 'other']);

/**
The dates a form holds as the server takes them. A year left empty is left out.
*/
export function datesOf(rows: readonly DateRow[]): PeopleDateInput[] {
  return rows.map((row) => {
    const kind = kinds.has(row.kind) ? (row.kind as PeopleDateInput['kind']) : 'birthday';
    const label = row.label.trim();
    return {
      kind,
      ...(kind === 'other' && label !== '' && { label }),
      month: Number(row.month),
      day: Number(row.day),
      ...(row.year.trim() !== '' && { year: Number(row.year) }),
    };
  });
}
