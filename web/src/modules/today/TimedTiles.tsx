import { Box, Group, Stack } from '@mantine/core';
import { IconCalendarEvent } from '@tabler/icons-react';
import { clockText, minutesOf } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import { Badge, FitList, Icon, MoreLine, PersonAvatar, ReadWords, Text, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useLeaveTimes, useTomorrowPlan } from './useTimed';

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
      {({ leaveTimes, people }) => {
        const rows = size && LEAVE_ROWS[size];
        const more = hidden(leaveTimes.length, rows);
        return (
          <Stack gap="sm">
            {leaveTimes.slice(0, rows ?? leaveTimes.length).map((leave) => {
              const who = people.find((person) => person.id === leave.personId);
              if (!who) return null;
              const at = minutesOf(leave.start, now.timezone);
              const soon = soonWords(at - now.minutes);
              return (
                <Group key={leave.personId} gap="sm" wrap="nowrap" justify="space-between">
                  <Group gap="sm" wrap="nowrap">
                    <PersonAvatar name={who.name} color={who.color} size="md" />
                    <ReadWords
                      says={`${who.name} leaves at ${clockText(at)}.`}
                      name={`${who.name} leaves`}
                    >
                      <Text kind="strong" size="lg">
                        {who.name}
                      </Text>
                    </ReadWords>
                  </Group>
                  <Group gap="xs" wrap="nowrap">
                    {soon ? <Badge tone="plain">{soon}</Badge> : null}
                    <Title order={2}>{clockText(at)}</Title>
                  </Group>
                </Group>
              );
            })}
            {more > 0 ? <MoreLine count={more} /> : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
What tomorrow holds, for the evening. Stands in for Leave times once the
morning is over.
*/
export function TomorrowsPlan() {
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
      {(plan) => (
        <FitList
          label="Tomorrow's plan"
          noun="events"
          singular="event"
          items={plan.items}
          keyOf={(item) => `${item.start}|${item.title}`}
          unlisted={plan.more}
          isSpread
        >
          {(item) => (
            <Box
              display="grid"
              style={{
                gridTemplateColumns: 'auto 6em 1fr',
                columnGap: 'var(--mantine-spacing-sm)',
                alignItems: 'center',
              }}
            >
              <Icon of={IconCalendarEvent} size="md" />
              <Text kind="strong">
                {item.isAllDay ? 'All day' : clockText(minutesOf(item.start, timezone))}
              </Text>
              <Text truncate miw={0}>
                {item.title}
              </Text>
            </Box>
          )}
        </FitList>
      )}
    </WidgetTile>
  );
}
