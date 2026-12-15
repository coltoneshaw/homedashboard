import { createSampleStore } from '@/lib/sampleStore';
import { sampleApprovals, sampleDecided } from './moneyFixtures';
import type { Approval, Decision } from './moneyFixtures';

interface Money {
  waiting: readonly Approval[];
  decided: readonly Decision[];
  isCheckedIn: boolean;
}

const store = createSampleStore<Money>({
  waiting: sampleApprovals,
  decided: sampleDecided,
  isCheckedIn: false,
});

/**
What the Money tiles share: what is waiting for a yes, what was answered,
and whether this month's check-in happened. Answers last while the app is
open until the budget is connected.
*/
export function useMoney() {
  const money = store.useValue();
  return {
    ...money,
    decide: (approval: Approval, answer: Decision['answer']) => {
      store.change((previous) => ({
        ...previous,
        waiting: previous.waiting.filter((each) => each.id !== approval.id),
        decided: [{ ...approval, answer }, ...previous.decided],
      }));
    },
    toggleCheckIn: () => {
      store.change((previous) => ({ ...previous, isCheckedIn: !previous.isCheckedIn }));
    },
  };
}
