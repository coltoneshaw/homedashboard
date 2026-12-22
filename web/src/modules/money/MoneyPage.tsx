import { useSearchParams } from 'react-router';
import { BoardPage, useNow, useSession } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { monthName } from './budgetWords';
import { KidMoneyGate } from './KidMoneyGate';
import { KidMoneyPage } from './KidMoneyPage';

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
  const kid = Number(useSearchParams()[0].get('kid'));
  // `/money?kid=3` is that kid's own page: it asks for their PIN at the wall.
  // This comes before the session-kid check below, so the gate stays mounted
  // when the right PIN turns the session into that kid's, and can end it.
  return Number.isSafeInteger(kid) && kid > 0 ? <KidMoneyGate personId={kid} /> : <OwnMoneyPage />;
}

function OwnMoneyPage() {
  const { today } = useNow();
  const asked = useSession();
  // Nothing is drawn until the server says who is here, as at a kid's PIN:
  // drawing the parents' board first would ask for it, and for the budget,
  // from a kid's own phone.
  if (asked.isPending) return null;
  const session = asked.data;
  // A kid, on their own phone or after their own PIN at the wall, is sent
  // their own Money screen: the server sends the kid's read to nobody else.
  if (session?.role === 'kid' && session.personId !== undefined)
    return <KidMoneyPage personId={session.personId} />;
  return (
    <BoardPage
      board="money"
      defaults={defaults}
      title={`Money · ${monthName(today)}`}
      isParentsBoard
    />
  );
}
