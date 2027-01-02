import { Box, Group, UnstyledButton } from '@mantine/core';
import { useNavigate } from 'react-router';
import { clockText, minutesOf } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import {
  Badge,
  datePictures,
  type DateKind,
  FitList,
  Icon,
  PersonAvatar,
  ReadWords,
  Text,
  Title,
} from '@/shared/ds';
import { useLeaveTimes, useTomorrowPlan } from './useTimed';

function soonWords(minutesAway: number) {
  if (minutesAway < 0) return undefined;
  if (minutesAway === 0) return 'now';
  if (minutesAway < 60) return `in ${minutesAway} min`;
  const hours = Math.floor(minutesAway / 60);
  const rest = minutesAway % 60;
  return rest === 0 ? `in ${hours} h` : `in ${hours} h ${rest} min`;
}

/**
When each person has to be out of the door today, from the first event of the
morning that involves them. "In 35 min" counts from the household clock.
Only whole rows show, as many as the tile holds; the rest are counted.
*/
export function LeaveTimes() {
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
        <FitList
          label="Leave times"
          noun="people"
          singular="person"
          items={leaveTimes.filter((leave) =>
            people.some((person) => person.id === leave.personId),
          )}
          keyOf={(leave) => String(leave.personId)}
        >
          {(leave) => {
            const who = people.find((person) => person.id === leave.personId);
            if (!who) return null;
            const at = minutesOf(leave.start, now.timezone);
            const soon = soonWords(at - now.minutes);
            return (
              // A narrow tile puts the clock under the name, never past the edge.
              <Group gap="sm" justify="space-between">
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
          }}
        </FitList>
      )}
    </WidgetTile>
  );
}

/**
What tomorrow holds, for the evening. Stands in for Leave times once the
morning is over.
*/
export function TomorrowsPlan() {
  const query = useTomorrowPlan();
  const navigate = useNavigate();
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
        >
          {(item) => {
            const row = (
              <Box
                display="grid"
                style={{
                  gridTemplateColumns: 'auto 6em 1fr',
                  columnGap: 'var(--mantine-spacing-sm)',
                  alignItems: 'center',
                }}
              >
                <Icon of={datePictures[pictureOf(item.kind)]} size="md" />
                <Text kind="strong">
                  {item.isAllDay ? 'All day' : clockText(minutesOf(item.start, timezone))}
                </Text>
                <Text truncate miw={0}>
                  {item.title}
                </Text>
              </Box>
            );
            const { page } = item;
            // A date another page put on the plan opens that page, as the server named it.
            if (page === undefined) return row;
            return (
              <UnstyledButton
                w="100%"
                onClick={() => {
                  void navigate(page);
                }}
              >
                {row}
              </UnstyledButton>
            );
          }}
        </FitList>
      )}
    </WidgetTile>
  );
}

/**
The icon key of a Today line's kind.
*/
function pictureOf(kind: 'event' | 'project' | 'travel' | 'goal' | 'special_date'): DateKind {
  if (kind === 'event') return 'allDay';
  if (kind === 'special_date') return 'special';
  return kind;
}
