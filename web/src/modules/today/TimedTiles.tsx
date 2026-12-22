import { Fragment } from 'react';
import { Box, Group, Stack } from '@mantine/core';
import { IconCalendarEvent } from '@tabler/icons-react';
import { minutesOf } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import { Badge, Icon, PersonAvatar, Text, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useLeaveTimes, useTomorrowPlan } from './useTimed';

/**
Minutes since midnight as a 24-hour time without a leading zero on the hour:
"8:05", "15:30".
*/
function hourMinute(minutes: number) {
  return `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}`;
}

function soonWords(minutesAway: number) {
  if (minutesAway < 0) return undefined;
  if (minutesAway === 0) return 'now';
  if (minutesAway < 60) return `in ${minutesAway} min`;
  const hours = Math.floor(minutesAway / 60);
  const rest = minutesAway % 60;
  return rest === 0 ? `in ${hours} h` : `in ${hours} h ${rest} min`;
}

function hidden(count: number, rows: number | undefined) {
  return rows === undefined ? 0 : Math.max(0, count - rows);
}

/**
How many whole rows fit in each shape. A row never shows cut off: what does
not fit is counted in "+ N more".
*/
const LEAVE_ROWS: Partial<Record<TileSize, number>> = {
  '2x1': 2,
  '2x2': 4,
  '2x3': 6,
};
const PLAN_ROWS: Partial<Record<TileSize, number>> = {
  '2x1': 3,
  '2x2': 6,
  '2x3': 6,
};

/**
When each person has to be out of the door today, from the first event of the
morning that involves them. "In 35 min" counts from the household clock.
*/
export function LeaveTimes({ size }: { size?: TileSize } = {}) {
  const query = useLeaveTimes();
  const now = useNow();
  return (
    <WidgetTile
      label="Leave times"
      owner="family"
      query={query}
      isEmpty={(data) => data.leaveTimes.length === 0}
      emptyTitle="Nobody leaves early today"
    >
      {({ leaveTimes, people }) => (
        <Stack gap="sm">
          {leaveTimes.slice(0, (size && LEAVE_ROWS[size]) ?? leaveTimes.length).map((leave) => {
            const who = people.find((person) => person.id === leave.personId);
            if (!who) return null;
            const at = minutesOf(leave.start, now.timezone);
            const soon = soonWords(at - now.minutes);
            return (
              // In a narrow tile the time goes under the name rather than past the edge.
              <Group key={leave.personId} gap="sm" justify="space-between">
                <Group gap="sm" wrap="nowrap">
                  <PersonAvatar name={who.name} color={who.color} size="md" />
                  <Text kind="strong" size="lg">
                    {who.name}
                  </Text>
                </Group>
                <Group gap="xs" wrap="nowrap" ml="auto">
                  {soon ? <Badge tone="plain">{soon}</Badge> : null}
                  <Title order={2}>{hourMinute(at)}</Title>
                </Group>
              </Group>
            );
          })}
          {hidden(leaveTimes.length, size && LEAVE_ROWS[size]) > 0 ? (
            <Text tone="quiet">{`+ ${hidden(leaveTimes.length, size && LEAVE_ROWS[size])} more`}</Text>
          ) : null}
        </Stack>
      )}
    </WidgetTile>
  );
}

/**
What tomorrow holds, for the evening. Stands in for Leave times once the
morning is over.
*/
export function TomorrowsPlan({ size }: { size?: TileSize } = {}) {
  const query = useTomorrowPlan();
  const { timezone } = useNow();
  return (
    <WidgetTile
      label="Tomorrow's plan"
      emphasis="lead"
      query={query}
      isEmpty={(plan) => plan.items.length === 0}
      emptyTitle="Nothing planned for tomorrow"
    >
      {(plan) => {
        const more = plan.more + hidden(plan.items.length, size && PLAN_ROWS[size]);
        return (
          <Stack gap="sm">
            <Box
              display="grid"
              style={{
                gridTemplateColumns: 'auto auto 1fr',
                columnGap: 'var(--mantine-spacing-sm)',
                rowGap: 'var(--mantine-spacing-sm)',
                alignItems: 'center',
              }}
            >
              {plan.items.slice(0, (size && PLAN_ROWS[size]) ?? plan.items.length).map((item) => (
                <Fragment key={`${item.start}|${item.title}`}>
                  <Icon of={IconCalendarEvent} size="md" />
                  <Text kind="strong">
                    {item.isAllDay ? 'All day' : hourMinute(minutesOf(item.start, timezone))}
                  </Text>
                  <Text truncate miw={0}>
                    {item.title}
                  </Text>
                </Fragment>
              ))}
            </Box>
            {more > 0 ? <Text tone="quiet">{`+ ${more} more`}</Text> : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
