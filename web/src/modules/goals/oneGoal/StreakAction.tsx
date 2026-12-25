import { useState } from 'react';
import { Button, ConfirmDialog } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';

interface StreakActionProperties {
  goal: GoalDetail;
  /**
  Whether this reader is shown the buttons that change a goal: what the server said they may, or a bare wall's parent buttons.
  */
  isManaged: boolean;
}

/**
Start the streak again, for a parent, on a goal that has a streak going. The streak then counts from
today; what was hit before stays in the record. The server decides and its refusal shows as it wrote
it. Nothing is drawn for anyone else, for a goal with no streak or for a closed one.
*/
export function StreakAction({ goal, isManaged }: StreakActionProperties) {
  const change = useChangeGoal();
  const [isAsking, setIsAsking] = useState(false);
  const hasStreak = goal.tracks.some((track) => (track.streak?.count ?? 0) > 0);
  if (!isManaged || !hasStreak || goal.state === 'closed') return null;
  return (
    <>
      <Button
        kind="quiet"
        onClick={() => {
          setIsAsking(true);
        }}
      >
        Start the streak again
      </Button>
      <ConfirmDialog
        opened={isAsking}
        title="Start the streak again?"
        confirmLabel="Start again"
        cancelLabel="Cancel"
        kind="primary"
        onClose={() => {
          setIsAsking(false);
        }}
        onConfirm={() => change.mutateAsync({ id: goal.id, change: { isStreakKept: false } })}
      >
        The streak counts from today. What was hit before stays in the record.
      </ConfirmDialog>
    </>
  );
}
