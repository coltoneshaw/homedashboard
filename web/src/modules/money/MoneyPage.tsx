import { BoardPage, useNow } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { monthName } from './budgetWords';

/**
How the Money screen starts: the month's budget beside what is left to
spend and the pots; what is coming up and what waits for a parent; then
what the family asked for, the money goals, the year and the check-in.
*/
const defaults: readonly Placement[] = [
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
  { id: 'money.left', widget: 'money.left', size: '2x1' },
  { id: 'money.review', widget: 'money.review', size: '1x1' },
  { id: 'money.pots', widget: 'money.pots', size: '2x2' },
  { id: 'money.coming', widget: 'money.coming', size: '2x1' },
  { id: 'money.approvals', widget: 'money.approvals', size: '2x1' },
  { id: 'goals.money', widget: 'goals.money', size: '2x2' },
  { id: 'money.decided', widget: 'money.decided', size: '2x1' },
  { id: 'money.year', widget: 'money.year', size: '2x1' },
  { id: 'money.checkin', widget: 'money.checkin', size: '2x1' },
];

/**
The Money screen: the month's budget as bars against how much of the month
has gone, the money goals, what is waiting for a yes, and the year so far.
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
