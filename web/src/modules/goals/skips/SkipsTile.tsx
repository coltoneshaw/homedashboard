import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Button, Callout, Text, Tile } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useRemoveGoalSkip } from '../api/useRemoveGoalSkip';
import { windowNoun } from '../oneGoal/goalFacts';
import { SkipDialog } from './SkipDialog';
import { skipLine } from './skipWords';

/**
The windows of a goal that are not time for it, and for a reader who manages the goal a way to skip
one or take a skip off. A reason is sent only to a parent and shows when it is there. A gap Goals
left (paused) is not the reader's to remove.
*/
export function SkipsTile({ goal, isManaged }: { goal: GoalDetail; isManaged: boolean }) {
  const remove = useRemoveGoalSkip();
  const [isAsking, setIsAsking] = useState(false);
  const canSkip = isManaged && goal.state !== 'closed';
  if (goal.skips.length === 0 && !canSkip) return null;
  return (
    <Tile label="Skips">
      <Stack gap="sm">
        {goal.skips.map((skip) => (
          <Group key={skip.id} justify="space-between" wrap="nowrap" gap="md">
            <Stack gap={0}>
              <Text kind="strong">{skipLine(skip)}</Text>
              {skip.reason === '' ? null : (
                <Text size="sm" tone="quiet">
                  {skip.reason}
                </Text>
              )}
            </Stack>
            {isManaged && skip.kind === 'skip' ? (
              <Button
                kind="quiet"
                loading={remove.isPending && remove.variables === skip.id}
                disabled={remove.isPending}
                onClick={() => {
                  remove.mutate(skip.id);
                }}
              >
                Remove
              </Button>
            ) : null}
          </Group>
        ))}
        {remove.error ? <Callout kind="error" title={remove.error.message} /> : null}
        {canSkip ? (
          <Group>
            <Button
              kind="quiet"
              onClick={() => {
                setIsAsking(true);
              }}
            >
              {`Skip this ${windowNoun(goal)}`}
            </Button>
          </Group>
        ) : null}
      </Stack>
      <SkipDialog
        goal={goal}
        isOpen={isAsking}
        onClose={() => {
          setIsAsking(false);
        }}
      />
    </Tile>
  );
}
