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
Closes a goal with how it ended.
*/
export function EndGoalDialog({ goal, isOpen, onClose }: EndGoalDialogProperties) {
  const change = useChangeGoal();
  const [draft, setDraft] = useState<EndDraft>({ outcome: 'reached' });
  return (
    <Dialog opened={isOpen} onClose={onClose} title={`Close ${goal.title}`}>
      <Form
        fields={[{ kind: 'select', key: 'outcome', label: 'How did it end?', options: outcomes }]}
        value={draft}
        onChange={setDraft}
        submitLabel="Close goal"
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
