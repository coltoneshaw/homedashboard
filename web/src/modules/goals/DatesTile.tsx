import { Group, Stack } from '@mantine/core';
import { longDay, shortDay, weekdayName } from '@/lib/dates';
import { WidgetTile } from '@/shared/board';
import { BigNumber, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalList } from './api/useGoalList';
import classes from './DatesTile.module.css';
import { Fit } from './Fit';
import { datesOf } from './goalSummary';
import type { DateItem } from './goalSummary';
import { previewList } from './previewGoals';

function daysWords(count: number): string {
  if (count === 0) return 'Today';
  return count === 1 ? '1 day' : `${String(count)} days`;
}

function weekdayDay(day: string): string {
  return `${weekdayName(day).slice(0, 3)} ${shortDay(day)}`;
}

function DatesView({ items, size }: { items: readonly DateItem[]; size: TileSize }) {
  const [first, second, ...rest] = items;
  if (!first) return <Text tone="quiet">Nothing coming up</Text>;
  const head = (
    <Stack gap="xs" miw={0}>
      <BigNumber big={String(first.daysLeft)} small={first.daysLeft === 1 ? 'sleep' : 'sleeps'} />
      <Text kind="strong">{`until ${first.title}`}</Text>
      <Text size="sm">{longDay(first.on)}</Text>
    </Stack>
  );
  if (size === '1x1') {
    return (
      <Fit max={1}>
        {(level) => (
          <Stack gap="md" justify="space-between" flex={1} miw={0}>
            {head}
            {second && level >= 1 ? (
              <Stack gap={0}>
                <Text size="sm" tone="quiet">
                  Then
                </Text>
                <Text
                  size="sm"
                  kind="strong"
                >{`${second.title}, in ${daysWords(second.daysLeft)}`}</Text>
              </Stack>
            ) : null}
          </Stack>
        )}
      </Fit>
    );
  }
  const all = [second, ...rest].filter((item) => item !== undefined);
  return (
    <Fit max={6}>
      {(level) => {
        const later = all.slice(0, Math.max(0, Math.min(level - 1, 5)));
        return (
          <Group gap="md" align="stretch" wrap="wrap" flex={1} miw={0}>
            <Stack gap="md" justify="space-between" miw={0} className={pick(classes, 'column')}>
              {head}
              {first.next === '' || level < 1 ? null : (
                <Text size="sm">{`Still to do · ${first.next}`}</Text>
              )}
            </Stack>
            <Stack
              gap="sm"
              role="list"
              aria-label="Coming up"
              miw={0}
              className={pick(classes, 'column')}
            >
              {later.map((item) => (
                <Group
                  key={item.key}
                  justify="space-between"
                  wrap="nowrap"
                  gap="sm"
                  role="listitem"
                  miw={0}
                >
                  <Stack gap={0} miw={0}>
                    <Text kind="strong" truncate="end">
                      {item.title}
                    </Text>
                    <Text size="sm" tone="quiet" truncate="end">
                      {`${item.isDate ? '' : 'by '}${weekdayDay(item.on)}`}
                    </Text>
                  </Stack>
                  <Text kind="strong" flex="none">
                    {daysWords(item.daysLeft)}
                  </Text>
                </Group>
              ))}
            </Stack>
          </Group>
        );
      }}
    </Fit>
  );
}

/**
What is coming up: the soonest date in sleeps, and when wide the next dates with how long to each.
*/
export function DatesTile({ size }: { size: TileSize }) {
  const goals = useGoalList({ state: 'active' });
  return (
    <WidgetTile label="Coming up">
      <QueryState query={goals} errorTitle="Could not load the dates">
        {(list) => <DatesView items={datesOf(list.goals)} size={size} />}
      </QueryState>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile.
*/
export function DatesPreview() {
  return (
    <WidgetTile label="Coming up">
      <DatesView items={datesOf(previewList.goals)} size="2x1" />
    </WidgetTile>
  );
}
