import { ApiError } from '@/lib/api';
import { BoardPage, Page } from '@/shared/board';
import { Notice } from '@/shared/ds';
import type { Placement } from '@/shared/board';
import { useKidFrame } from './useKidFrame';
import { useKidMoney } from './useKidMoney';

const NOT_ALLOWED = 403;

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
is sent; this page draws all of it and hides none. When it refuses the
reader the whole answer (another kid), the page is one line: "Fi's money is
not shown here." A single refused tile on another board keeps its own notice.
*/
export function KidMoneyPage({ personId }: { personId: number }) {
  const frame = useKidFrame(personId);
  // The tiles' own answer, the same request: when the server refuses this
  // reader all of it, the page says so once, not every tile.
  const money = useKidMoney(personId);
  // The board waits for that answer: a reader refused the whole of it never asks for the board.
  if (money.isPending) return <Page {...frame}>{null}</Page>;
  if (money.error instanceof ApiError && money.error.status === NOT_ALLOWED) {
    return (
      <Page {...frame}>
        <Notice kind="not-shown" title={`${frame.title} is not shown here.`} />
      </Page>
    );
  }
  return (
    <BoardPage
      key={personId}
      board={`money.kid.${String(personId)}`}
      defaults={defaults}
      {...frame}
      personId={personId}
    />
  );
}
