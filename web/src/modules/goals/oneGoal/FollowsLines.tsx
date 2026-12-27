import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { useRegistry, useShouldShowParentButtons } from '@/shared/board';
import { Button, Callout, Text } from '@/shared/ds';
import type { GoalChoice, GoalDetail, GoalPicked } from '@/lib/wire';
import { useGoalTypes } from '../api/useGoalTypes';
import { useOfferedChoices } from '../api/useOfferedChoices';
import { shouldShowGoalEdits } from '../parts/goalEdits';
import { PickAgainDialog } from './PickAgainDialog';
import { SourceLines } from './SourceLines';

/**
The names of what was picked, as the module lists them now. A pick the module no longer lists is
left out: the source's own lines say what is gone.
*/
function pickedNames(
  picked: GoalPicked | undefined,
  choices: Record<string, readonly GoalChoice[] | 'failed'>,
): string[] {
  return Object.entries(picked ?? {}).flatMap(([field, values]) => {
    const list = choices[field];
    return list === undefined || list === 'failed'
      ? []
      : values.flatMap((value) => list.find((each) => each.value === value)?.label ?? []);
  });
}

/**
What a goal that counts another screen's number follows, said in Edit goal: the number and what was
picked, where it stands, and Pick again when what it counted is gone, for whoever the full screen
offers it to, in one callout apart from the fields: the attention color when something it counts is
gone. While its module is off the offer is not listed, so the module's name stands in. Nothing for a goal that follows nothing.
*/
export function FollowsLines({ goal }: { goal: GoalDetail }) {
  const types = useGoalTypes();
  const { modules } = useRegistry();
  const isShowingParentButtons = useShouldShowParentButtons();
  const [isPicking, setIsPicking] = useState(false);
  const type = types.data?.types.find((each) => each.key === goal.typeKey && each.module);
  const choices = useOfferedChoices(type?.key ?? '', type?.fields ?? []);
  const { source } = goal;
  if (!source) return null;
  const what = type?.label ?? modules.find((each) => each.id === source.module)?.name;
  const names = pickedNames(source.picked, choices);
  const canPickAgain =
    shouldShowGoalEdits(goal.can, isShowingParentButtons) &&
    source.state === 'missing' &&
    type !== undefined;
  const isGone = source.state === 'missing' || source.state === 'partial';
  return (
    <Callout kind={isGone ? 'attention' : 'info'} title="Follows">
      <Stack gap="xs">
        {what ? <Text>{[what, ...names].join(' · ')}</Text> : null}
        <SourceLines source={source} />
        {canPickAgain ? (
          <Group>
            <Button
              kind="quiet"
              onClick={() => {
                setIsPicking(true);
              }}
            >
              Pick again
            </Button>
            <PickAgainDialog
              goal={goal}
              type={type}
              isOpen={isPicking}
              onClose={() => {
                setIsPicking(false);
              }}
            />
          </Group>
        ) : null}
      </Stack>
    </Callout>
  );
}
