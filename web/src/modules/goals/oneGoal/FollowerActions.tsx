import { useState } from 'react';
import { Group } from '@mantine/core';
import { Button, ConfirmDialog } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';
import { useGoalTypes } from '../api/useGoalTypes';
import { PickAgainDialog } from './PickAgainDialog';

interface FollowerActionsProperties {
  goal: GoalDetail;
  /**
  Whether this reader is shown the buttons that change a goal: what the server said they may, or a bare wall's parent buttons.
  */
  isManaged: boolean;
}

/**
What a parent may do with a goal that follows another screen's number: pick again when what it
followed is gone, and take entries by hand too. The server decides both and its refusal shows as it
wrote it. Nothing is drawn for anyone else, for a goal that follows nothing or for a closed one.
*/
export function FollowerActions({ goal, isManaged }: FollowerActionsProperties) {
  const types = useGoalTypes();
  const change = useChangeGoal();
  const [isPicking, setIsPicking] = useState(false);
  const [isAsking, setIsAsking] = useState(false);
  const { source } = goal;
  if (!isManaged || !source || goal.state === 'closed') return null;
  const type = types.data?.types.find((each) => each.key === goal.typeKey);
  const canPickAgain = source.state === 'missing' && type !== undefined;
  const canLogByHand = source.hand === 'none';
  if (!canPickAgain && !canLogByHand) return null;
  return (
    <Group gap="sm">
      {canPickAgain ? (
        <Button
          kind="quiet"
          onClick={() => {
            setIsPicking(true);
          }}
        >
          Pick again
        </Button>
      ) : null}
      {canLogByHand ? (
        <Button
          kind="quiet"
          onClick={() => {
            setIsAsking(true);
          }}
        >
          Log by hand
        </Button>
      ) : null}
      {canPickAgain ? (
        <PickAgainDialog
          goal={goal}
          type={type}
          isOpen={isPicking}
          onClose={() => {
            setIsPicking(false);
          }}
        />
      ) : null}
      <ConfirmDialog
        opened={isAsking}
        title="Log by hand?"
        confirmLabel="Log by hand"
        cancelLabel="Cancel"
        kind="primary"
        onClose={() => {
          setIsAsking(false);
        }}
        onConfirm={() => change.mutateAsync({ id: goal.id, change: { hand: 'beside' } })}
      >
        Once on, this goal takes entries by hand too. This cannot be turned off.
      </ConfirmDialog>
    </Group>
  );
}
