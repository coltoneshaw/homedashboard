import { formatQuantity } from '@/lib/quantity';
import type { Goal, GoalEntry } from '@/lib/wire';
import { Figure } from '@/shared/ds';

/**
What an entry added: its note, else the amount with its unit ("10 min", "+1 book"). An entry on a goal in money says its note, else the amount the server sent to a parent (owner, q449, 2026-12-25); to anyone else it says nothing.
*/
export function EntryWords({ entry, goal }: { entry: GoalEntry; goal: Goal | undefined }) {
  if (entry.note !== '') return entry.note;
  if (goal?.unit.kind === 'money') return entry.amount ?? null;
  if (!goal || goal.unit.kind === 'money' || goal.unit.kind === 'none') return null;
  const { decimals, label, kind } = goal.unit;
  const sign = kind === 'count' && entry.valueMilli > 0 ? '+' : '';
  return (
    <>
      {sign}
      <Figure value={formatQuantity(entry.valueMilli, decimals)} />
      {label === '' ? '' : ` ${label}`}
    </>
  );
}
