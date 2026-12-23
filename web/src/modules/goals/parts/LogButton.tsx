import { Stack } from '@mantine/core';
import { Button } from '@/shared/ds';
import type { Goal, GoalTrack } from '@/lib/wire';
import { useGoalLog } from './useGoalLog';

interface LogButtonProperties {
  goal: Pick<Goal, 'id' | 'title' | 'unit' | 'can' | 'shape' | 'audience'>;
  track: GoalTrack;
}

/**
Log on a goal's number, where a tile's own action is not the place: a row of
asks, the goal's sheet. Nothing is drawn when the reader may not log it.
*/
export function LogButton({ goal, track }: LogButtonProperties) {
  const { action, aside } = useGoalLog(goal, track);
  return action ? (
    <Stack gap="xs" align="flex-start">
      <Button kind="family" loading={action.isBusy} onClick={action.onRun}>
        {action.label}
      </Button>
      {aside}
    </Stack>
  ) : null;
}
