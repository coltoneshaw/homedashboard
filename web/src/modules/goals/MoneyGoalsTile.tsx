import { Group, Stack } from '@mantine/core';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import { Text } from '@/shared/ds';
import { useGoalList } from './api/useGoalList';
import { GoalDrawing } from './parts/GoalDrawing';
import { trackOf } from './parts/trackOf';

/**
The family's money goals as shares, never amounts: the words the server gives
for a number with no amount in it.
*/
export function MoneyGoalsTile() {
  const query = useGoalList({ state: 'active' });
  return (
    <WidgetTile
      label="Money goals"
      hint="How far, never how much"
      query={query}
      isEmpty={(list) =>
        list.goals.every((goal) => goal.unit.kind !== 'money') && !list.isMoreForParents
      }
      emptyTitle="No money goals yet"
      isEmptyCentered
    >
      {(list) => {
        const moneyGoals = list.goals.filter((goal) => goal.unit.kind === 'money');
        return (
          <>
            <Stack gap="sm" flex={1} justify="space-between">
              {moneyGoals.map((goal) => {
                const track = trackOf(goal, undefined);
                const standing = track?.standingInWords ?? '';
                return (
                  <Stack key={goal.id} gap={0}>
                    <Group justify="space-between" wrap="nowrap">
                      <Text kind="strong">{goal.title}</Text>
                      {standing === '' ? null : (
                        <Text size="sm" tone="quiet">
                          {standing}
                        </Text>
                      )}
                    </Group>
                    {track ? <GoalDrawing goal={goal} track={track} size="lg" /> : null}
                  </Stack>
                );
              })}
            </Stack>
            <MoreForParentsLine isMore={list.isMoreForParents} />
          </>
        );
      }}
    </WidgetTile>
  );
}
