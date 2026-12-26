import { useState } from 'react';
import { Dialog, Form, Text } from '@/shared/ds';
import { pickFields, pickedOf, settlePicks } from '@/shared/board';
import type { Picks } from '@/shared/board';
import type { GoalDetail, GoalType } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';
import { useOfferedChoices } from '../api/useOfferedChoices';
import { fieldsOf } from '../forms/offered';

interface PickAgainDialogProperties {
  goal: GoalDetail;
  type: GoalType;
  isOpen: boolean;
  onClose: () => void;
}

/**
Picks again what a goal follows, from the same fields its type was made with, after what it was
picking is gone. It starts empty: the old pick is not shown. What was logged stays and the new pick
counts from the day of the switch, and the form says so. The server checks the new one as it did
when the goal was made and says no in its own words; the goal's source then shows how it reads.
*/
export function PickAgainDialog({ goal, type, isOpen, onClose }: PickAgainDialogProperties) {
  const change = useChangeGoal();
  const choices = useOfferedChoices(type.key, type.fields ?? []);
  const [draft, setDraft] = useState<Picks>(() => settlePicks({}, fieldsOf(type)));
  return (
    <Dialog opened={isOpen} onClose={onClose} title="Pick again">
      <Form
        fields={pickFields<Picks>(fieldsOf(type), choices)}
        value={draft}
        onChange={setDraft}
        submitLabel="Save"
        isBusy={change.isPending}
        error={change.error?.message}
        onCancel={onClose}
        onSubmit={(value) => {
          change.mutate(
            { id: goal.id, change: { picked: pickedOf(value, fieldsOf(type)) ?? {} } },
            {
              onSuccess: () => {
                setDraft(settlePicks({}, fieldsOf(type)));
                onClose();
              },
            },
          );
        }}
      >
        <Text tone="quiet">What is logged so far stays. The new pick counts from today.</Text>
      </Form>
    </Dialog>
  );
}
