import { useRef, useState } from 'react';
import { useFamily, useNow } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';
import { useGoalContainers } from '../api/useGoalContainers';
import { useGoalTypes } from '../api/useGoalTypes';
import { useMakeGoal } from '../api/useMakeGoal';
import { blankDraft, changeOf, draftOf, goalFields, newGoalOf, whoProblem } from './goalDraft';
import type { GoalDraft } from './goalDraft';

interface GoalFormDialogProperties {
  isOpen: boolean;
  onClose: () => void;
  /**
  The goal to change; left out to add one.
  */
  goal?: GoalDetail;
  /**
  Who a new goal starts out as for: the person whose page it is.
  */
  owners?: readonly number[];
}

/**
Adds a goal, or changes one. The server says who may: a refusal shows in the
form in its own words.
*/
export function GoalFormDialog(properties: GoalFormDialogProperties) {
  const { isOpen, onClose } = properties;
  return (
    <Dialog
      opened={isOpen}
      onClose={onClose}
      title={properties.goal ? 'Edit goal' : 'Add goal'}
      size="lg"
    >
      {isOpen ? <GoalFormBody {...properties} /> : null}
    </Dialog>
  );
}

function GoalFormBody({ goal, owners = [], onClose }: GoalFormDialogProperties) {
  const { people } = useFamily();
  const now = useNow();
  const types = useGoalTypes();
  const containers = useGoalContainers();
  const make = useMakeGoal();
  const change = useChangeGoal();
  const typeList = types.data?.types ?? [];
  const containerList = containers.data?.containers ?? [];
  const [draft, setDraft] = useState<GoalDraft | undefined>(undefined);
  const [problem, setProblem] = useState<string | undefined>(undefined);
  const shown = draft ?? (goal ? draftOf(goal) : blankDraft(typeList, containerList, owners));
  const fields = goalFields({
    ...(goal && { goal }),
    types: typeList,
    containers: containerList,
    people: people.map((person) => ({ id: person.id, name: person.name, color: person.color })),
  });
  const attempt = goal ? change : make;
  // A second tap before the first answer is back sends nothing.
  const sending = useRef(false);
  const done = {
    onSuccess: onClose,
    onSettled: () => {
      sending.current = false;
    },
  };
  return (
    <Form
      fields={fields}
      value={shown}
      onChange={(next) => {
        setProblem(undefined);
        setDraft(next);
      }}
      isBusy={attempt.isPending}
      error={problem ?? attempt.error?.message}
      onCancel={onClose}
      submitLabel={goal ? 'Save' : 'Add goal'}
      onSubmit={(value) => {
        if (sending.current) return;
        if (goal) {
          const refused = whoProblem(value.owners, value.supporters, goal.audience === 'people');
          if (refused) {
            setProblem(refused);
            return;
          }
          sending.current = true;
          change.mutate({ id: goal.id, change: changeOf(value, goal) }, done);
        } else {
          sending.current = true;
          make.mutate(newGoalOf(value, typeList, now.today), done);
        }
      }}
    />
  );
}
