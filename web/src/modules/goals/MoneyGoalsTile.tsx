import { Group, Stack } from '@mantine/core';
import { GoalDrawing, goalStanding, Notice, Text, Tile } from '@/shared/ds';
import { useGoals } from './goalsStore';

/**
The family's money goals as shares, never amounts.
*/
export function MoneyGoalsTile() {
  const { goals } = useGoals();
  const moneyGoals = goals.filter(
    (goal) => goal.pillar === 'Financial' && goal.progress.kind !== 'group',
  );
  return (
    <Tile label="Money goals" hint="How far, never how much">
      {moneyGoals.length === 0 ? (
        <Notice kind="empty" title="No money goals yet" />
      ) : (
        <Stack gap="sm" flex={1} justify="space-between">
          {moneyGoals.map((goal) => (
            <Stack key={goal.id} gap={0}>
              <Group justify="space-between" wrap="nowrap">
                <Text kind="strong">{goal.title}</Text>
                <Text size="sm" tone="quiet">
                  {goalStanding(goal.progress)}
                </Text>
              </Group>
              <GoalDrawing progress={goal.progress} label={goal.title} size="lg" />
            </Stack>
          ))}
        </Stack>
      )}
    </Tile>
  );
}
