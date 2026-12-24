import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useFamily, useNow } from '@/shared/board';
import type { GoalDetail } from '@/lib/wire';
import { useSkipGoal } from '../api/useSkipGoal';
import { windowNoun } from '../oneGoal/goalFacts';
import { skipWords } from './skipWords';
import { skippedNow } from './skippedNow';

interface SkipDraft {
  who: string;
  reason: string;
}

interface SkipDialogProperties {
  goal: GoalDetail;
  isOpen: boolean;
  onClose: () => void;
}

/**
Skips the window of the goal that holds today, for everyone on it or for one person when each has a number of their own. The reason is a parent's note and is not shown to anyone else. The server says no in its own words: a window already over, none, or already skipped.
*/
export function SkipDialog({ goal, isOpen, onClose }: SkipDialogProperties) {
  const skip = useSkipGoal();
  const { today } = useNow();
  const { people } = useFamily();
  const [draft, setDraft] = useState<SkipDraft>({ who: '', reason: '' });
  const covered = skippedNow(goal, today);
  const isPerPerson = goal.tracking === 'each' && goal.ownerIds.length > 1;
  const whoOptions = [
    ...(covered.personIds.length === 0 ? [{ value: '', label: 'Everyone' }] : []),
    ...people
      .filter(
        (person) => goal.ownerIds.includes(person.id) && !covered.personIds.includes(person.id),
      )
      .map((person) => ({ value: String(person.id), label: person.name })),
  ];
  // Once one owner is skipped, "Everyone" is no longer offered: the first person left is the pick.
  const who = whoOptions.some((option) => option.value === draft.who)
    ? draft.who
    : (whoOptions[0]?.value ?? '');
  const fields: FormField<SkipDraft>[] = [
    ...(isPerPerson
      ? [{ kind: 'select' as const, key: 'who' as const, label: 'For', options: whoOptions }]
      : []),
    { kind: 'text', key: 'reason', label: 'Reason' },
  ];
  return (
    <Dialog opened={isOpen} onClose={onClose} title={skipWords(windowNoun(goal))}>
      <Form
        fields={fields}
        value={{ ...draft, who }}
        onChange={setDraft}
        submitLabel="Save"
        isBusy={skip.isPending}
        error={skip.error?.message}
        onCancel={onClose}
        onSubmit={(value) => {
          const reason = value.reason.trim();
          skip.mutate(
            {
              goalId: goal.id,
              on: today,
              ...(isPerPerson && value.who !== '' && { personId: Number(value.who) }),
              ...(reason !== '' && { reason }),
            },
            {
              onSuccess: () => {
                setDraft({ who: '', reason: '' });
                onClose();
              },
            },
          );
        }}
      />
    </Dialog>
  );
}
