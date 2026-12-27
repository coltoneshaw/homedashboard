import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Badge, Button, Notice, PersonAvatar, pick, Text, Tile } from '@/shared/ds';
import { Page, useFamily, useNow, WidgetSlot } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { addDays, weekdayOf, weekdayShortDay } from '@/lib/dates';
import type { Goal } from '@/lib/wire';
import { useGoalList } from './api/useGoalList';
import { GoalStatus } from './parts/GoalStatus';
import { LogButton } from './parts/LogButton';
import { trackOf } from './parts/trackOf';
import classes from './ResetPage.module.css';

/**
One goal in the check-in: where it stands, how it is going, and Log when this
reader may log it. Who may is the server's answer.
*/
function CheckIn({ goal }: { goal: Goal }) {
  const track = trackOf(goal, undefined);
  return (
    <Group justify="space-between" gap="sm" align="flex-start" wrap="wrap">
      <Stack gap={0} flex="1 1 auto" miw={0}>
        <Text kind="strong" lineClamp={2}>
          {goal.title}
        </Text>
        {track ? (
          <Text tone="quiet" size="sm">
            {track.standing}
          </Text>
        ) : null}
      </Stack>
      {track ? (
        <Group gap="xs" wrap="wrap" align="flex-start">
          <GoalStatus track={track} />
          <LogButton goal={goal} track={track} />
        </Group>
      ) : null}
    </Group>
  );
}

/**
What is asked of the family in the week to come, from each goal's own ask.
*/
function Asked({ goals }: { goals: readonly Goal[] }) {
  const { today } = useNow();
  // The week to come is the next Monday to Sunday. On Monday that is the week
  // that began today, so the goal's own ask answers; any other day the next
  // week's ask does, and nothing due today or before is listed as coming.
  const isMonday = weekdayOf(today) === 1;
  const firstDay = isMonday ? today : addDays(today, 8 - weekdayOf(today));
  const asks = goals
    .map((goal) => {
      const track = trackOf(goal, undefined);
      return {
        id: goal.id,
        title: goal.title,
        by: track?.ask?.by,
        next: (isMonday ? track?.ask : track?.nextAsk)?.by,
      };
    })
    .toSorted((a, b) => (a.next ?? '').localeCompare(b.next ?? ''));
  // What was due before today and is still open.
  const overdue = asks
    .filter((ask): ask is typeof ask & { by: string } => ask.by !== undefined && ask.by < today)
    .toSorted((a, b) => a.by.localeCompare(b.by));
  const coming = asks
    .filter((ask): ask is typeof ask & { next: string } => ask.next !== undefined)
    .filter((ask) => ask.next >= firstDay && ask.next < addDays(firstDay, 7));
  if (coming.length === 0 && overdue.length === 0)
    return <Notice kind="empty" title="Nothing is asked this week" />;
  return (
    <Stack gap="sm">
      {coming.map((ask) => (
        <Ask key={ask.id} title={ask.title} words={`Due ${weekdayShortDay(ask.next)}`} />
      ))}
      {overdue.length === 0 ? null : (
        <>
          <Text kind="label">Overdue</Text>
          {overdue.map((ask) => (
            <Ask key={ask.id} title={ask.title} words={`Was due ${weekdayShortDay(ask.by)}`} />
          ))}
        </>
      )}
    </Stack>
  );
}

function Ask({ title, words }: { title: string; words: string }) {
  return (
    <Tile>
      <Stack gap={0}>
        <Text kind="strong" size="lg">
          {title}
        </Text>
        <Text tone="quiet">{words}</Text>
      </Stack>
    </Tile>
  );
}

/**
The Sunday reset: fifteen minutes, all together. Look back at the week from the
chores board, check in on each goal the server sends this reader, and see what
the week to come asks.
*/
export function ResetPage() {
  const { people: family } = useFamily();
  const navigate = useNavigate();
  const query = useGoalList({ state: 'active' });
  const { today } = useNow();
  // On Monday the week that just closed is yesterday's; any other day it is this one.
  const lastWeek = weekdayOf(today) === 1 ? addDays(today, -1) : undefined;

  return (
    <Page
      isFitted
      status={
        <Badge tone="plain" size="lg">
          15 to 20 minutes, all together
        </Badge>
      }
    >
      {/* Three across share the height between the header and the dock; stacked, each takes all it needs and the page scrolls. */}
      <SimpleGrid cols={{ base: 1, md: 3 }} spacing="lg" flex={{ base: '0 0 auto', md: 1 }} miw={0}>
        {/* Stacked, the week has most of a screen to fit its list into: a list needs a height to fit. */}
        <Tile label="1 · How did last week go?" isRaised h={{ base: '75dvh', md: '100%' }}>
          <WidgetSlot
            widget="chores.week"
            isEmbedded
            settings={lastWeek === undefined ? undefined : { date: lastWeek }}
          />
        </Tile>
        <Tile label="2 · Check in on goals" isRaised h="100%">
          <Stack gap="md" className={pick(classes, 'list')}>
            <QueryState query={query}>
              {(list) =>
                list.goals.length === 0 ? (
                  <Notice kind="empty" title="No goals yet" />
                ) : (
                  list.goals.map((goal) => <CheckIn key={goal.id} goal={goal} />)
                )
              }
            </QueryState>
          </Stack>
          <Group mt="auto" gap="sm">
            <Text kind="strong">Then each of us:</Text>
            {family.map((person) => (
              <Button
                key={person.id}
                kind="quiet"
                leftSection={<PersonAvatar name={person.name} color={person.color} size="sm" />}
                onClick={() => {
                  void navigate(`/goals/${person.id}`);
                }}
              >
                {person.name}
              </Button>
            ))}
          </Group>
        </Tile>
        <Tile tone="sun" label="3 · The week to come" isRaised h="100%">
          <Box className={pick(classes, 'list')}>
            <QueryState query={query}>{(list) => <Asked goals={list.goals} />}</QueryState>
          </Box>
          <Button
            size="xl"
            mt="auto"
            onClick={() => {
              void navigate('/today');
            }}
          >
            Go to Today
          </Button>
        </Tile>
      </SimpleGrid>
    </Page>
  );
}
