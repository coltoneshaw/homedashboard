import { useSearchParams } from 'react-router';
import { BoardPage, useNow } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { monthName } from './budgetWords';
import { KidMoneyGate } from './KidMoneyGate';

/**
How the Money screen starts: the month's budget, what is waiting for a yes
over what was decided, and the money goals; under them the year so far and
the monthly check-in.
*/
const defaults: readonly Placement[] = [
  { id: 'money.budget', widget: 'money.budget', size: '2x2' },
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
  const kid = Number(useSearchParams()[0].get('kid'));
  // `/money?kid=3` is that kid's own page: it asks for their PIN at the wall.
  if (Number.isSafeInteger(kid) && kid > 0) return <KidMoneyGate personId={kid} />;
  return (
    <BoardPage
      board="money"
      defaults={defaults}
      title={`Money · ${monthName(today)}`}
      isParentsBoard
    />
  );
}
