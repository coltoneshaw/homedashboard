import { Group, Stack } from '@mantine/core';
import { daysBetween, shortDay, weekdayName } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, Text, TextLink, tileSpan, Title } from '@/shared/ds';
import { everyWords } from './budgetWords';
import { useComing, useReview } from './useLedger';

/**
A day that is coming, as a person says it: "Today", "Tomorrow", "Friday",
"Jan 3".
*/
function comingDay(day: string, today: string): string {
  const away = daysBetween(today, day);
  if (away === 0) return 'Today';
  if (away === 1) return 'Tomorrow';
  return away < 7 ? weekdayName(day) : shortDay(day);
}

/**
How many items a tile has room to list, by how many cells tall it is.
*/
const ROWS_SHOWN = [3, 6, 9] as const;

/**
What is scheduled in the next two weeks: who is paid and when, and money
coming in. Never how much.
*/
export function ComingTile({ size }: WidgetProperties<unknown>) {
  const coming = useComing();
  const { today } = useNow();
  const room = ROWS_SHOWN[tileSpan(size).rows - 1] ?? ROWS_SHOWN[0];
  return (
    <WidgetTile
      label="Coming up"
      hint="The next two weeks"
      query={coming}
      isEmpty={(data) => data.items.length === 0}
      emptyTitle="Nothing scheduled"
      emptyDetail="Nothing comes out of the budget in the next two weeks."
    >
      {(data) => {
        const shown = data.items.slice(0, room);
        return (
          <Stack gap="sm" flex={1} role="list" aria-label="Coming up">
            {shown.map((item) => (
              <Group key={item.id} justify="space-between" wrap="nowrap" gap="sm" role="listitem">
                <Stack gap={0} miw={0}>
                  <Text kind="strong">{item.payee}</Text>
                  <Text size="sm" tone="quiet">
                    {[everyWords(item.every), item.category].filter(Boolean).join(' · ')}
                  </Text>
                </Stack>
                <Group gap="sm" wrap="nowrap">
                  {item.isIncome ? <Badge tone="strong">Coming in</Badge> : null}
                  <Text kind="strong">{comingDay(item.on, today)}</Text>
                </Group>
              </Group>
            ))}
            {data.items.length > shown.length ? (
              <Text size="sm" tone="quiet">{`And ${data.items.length - shown.length} more`}</Text>
            ) : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
A count with what it counts: "1 transaction", "3 transactions".
*/
function counted(count: number, what: string): string {
  return `${count} ${what}${count === 1 ? '' : 's'}`;
}

/**
What waits for a parent in the budget app, as counts, with the way to it.
*/
export function ReviewTile() {
  const review = useReview();
  return (
    <WidgetTile label="To review" query={review}>
      {(data) => {
        const waiting = data.unapproved + data.uncategorized;
        return (
          <Stack gap="xs" flex={1} justify="center">
            <Title order={3}>
              {waiting === 0 ? 'All caught up' : counted(waiting, 'thing') + ' to look at'}
            </Title>
            {data.unapproved > 0 ? (
              <Text>{`${counted(data.unapproved, 'transaction')} to approve`}</Text>
            ) : null}
            {data.uncategorized > 0 ? (
              <Text>{`${counted(data.uncategorized, 'transaction')} without a category`}</Text>
            ) : null}
            {data.link === '' ? null : (
              <TextLink href={data.link} target="_blank" rel="noreferrer">
                {data.linkLabel}
              </TextLink>
            )}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
