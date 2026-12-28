import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';

interface EndDraft {
  outcome: 'reached' | 'missed' | 'dropped';
}

const outcomes = [
  { value: 'reached', label: 'Reached' },
  { value: 'missed', label: 'Missed' },
  { value: 'dropped', label: 'Dropped' },
];

interface EndGoalDialogProperties {
  goal: GoalDetail;
  isOpen: boolean;
  onClose: () => void;
}

/**
Ends a goal with how it ended.
*/
export function EndGoalDialog({ goal, isOpen, onClose }: EndGoalDialogProperties) {
  const change = useChangeGoal();
  // Reached is offered first only when every number is reached; a goal short of it would end as reached at two taps.
  const [draft, setDraft] = useState<EndDraft>({
    outcome: goal.state === 'done' ? 'reached' : 'missed',
  });
  return (
    <Dialog opened={isOpen} onClose={onClose} title={`End ${goal.title}`}>
      <Form
        fields={[{ kind: 'select', key: 'outcome', label: 'How did it end?', options: outcomes }]}
        value={draft}
        onChange={setDraft}
        submitLabel="End goal"
        isBusy={change.isPending}
        error={change.error?.message}
        onCancel={onClose}
        onSubmit={(value) => {
          change.mutate(
            { id: goal.id, change: { state: 'closed', outcome: value.outcome } },
            { onSuccess: onClose },
          );
        }}
      />
    </Dialog>
  );
}
