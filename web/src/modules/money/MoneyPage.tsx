import { BoardPage, useNow } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { monthName } from './budgetWords';

/**
How the Money screen starts: the budget used and the days left, the money
goals as the goals module's own `goals.goal` tile (placed by id, one per
goal), and the budget by category.
*/
const defaults: readonly Placement[] = [
  { id: 'money.used', widget: 'money.used', size: '1x1' },
  { id: 'money.days', widget: 'money.days', size: '1x1' },
  ...['g-debt', 'g-reserve', 'g-eating'].map((goalId): Placement => ({
    id: `goals.goal:${goalId}`,
    widget: 'goals.goal',
    size: '1x1',
    settings: { goalId },
  })),
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
];

/**
The Money screen: the month's budget as bars against how much of the month
has gone, the money goals and the days left.
No amount of money is ever shown: percentages, bars, counts and words only.

It has no lock of its own. Who may open the page, and which categories
whoever opens it is sent, are both the server's answer to who is asking
(`docs/visibility.md`): to begin with, the parents alone.
*/
export function MoneyPage() {
  const { today } = useNow();
  return (
    <BoardPage
      board="money"
      defaults={defaults}
      title={`Money · ${monthName(today)}`}
      isParentsBoard
    />
  );
}
