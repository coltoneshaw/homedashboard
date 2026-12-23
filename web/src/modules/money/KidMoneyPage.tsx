import { BoardPage } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { useKidFrame } from './useKidFrame';

/**
What a kid's Money screen starts with, as drawn: their goal as a ring, their
spending money, how long a streak is, the days left, the climb and what was
kept, the family's goals, and the smaller counts.
*/
const defaults: readonly Placement[] = [
  { id: 'money.kidGoal', widget: 'money.kidGoal', size: '2x2' },
  { id: 'money.kidSpending', widget: 'money.kidSpending', size: '2x1' },
  { id: 'money.kidStreak', widget: 'money.kidStreak', size: '1x1' },
  { id: 'money.kidDays', widget: 'money.kidDays', size: '1x1' },
  { id: 'money.kidClimb', widget: 'money.kidClimb', size: '2x1' },
  { id: 'money.kidKept', widget: 'money.kidKept', size: '2x1' },
  { id: 'money.kidFamily', widget: 'money.kidFamily', size: '4x1' },
  { id: 'money.kidBuys', widget: 'money.kidBuys', size: '1x1' },
  { id: 'money.kidLast', widget: 'money.kidLast', size: '1x1' },
];

/**
A kid's own Money screen: only their own saving goal and spending money and
the family's shared goals, in percentages and words. The server decides what
is sent; this page draws all of it and hides none.
*/
export function KidMoneyPage({ personId }: { personId: number }) {
  return (
    <BoardPage
      key={personId}
      board={`money.kid.${String(personId)}`}
      defaults={defaults}
      {...useKidFrame(personId)}
      personId={personId}
    />
  );
}
