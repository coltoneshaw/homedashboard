import { Group, Stack } from '@mantine/core';
import { Badge, pick, Text, Tile, Title } from '@/shared/ds';
import type { DayEvent } from './meFixtures';
import classes from './MyDay.module.css';
import { clockOf, nextOf, stateOf, timeOf } from './personDay';

interface MyDayProperties {
  events: readonly DayEvent[];
  /**
  Minutes after midnight.
  */
  now: number;
  /**
  The day in words, shown opposite the label.
  */
  date: string;
  /**
  Bigger rows for a kid.
  */
  isBig: boolean;
}

/**
One person's events today, soonest first. What is over is quiet, and what
is happening now and what comes next are marked.
*/
export function MyDay({ events, now, date, isBig }: MyDayProperties) {
  const next = nextOf(events, now);
  return (
    <Tile label="My day" hint={date}>
      {events.length === 0 ? <Text tone="quiet">Nothing on today.</Text> : null}
      <Stack gap={isBig ? 'md' : 'sm'} flex={1} justify="space-evenly">
        {events.map((event) => {
          const state = stateOf(event, now);
          return (
            <Group key={event.id} gap="md" wrap="nowrap" justify="space-between">
              <Stack gap={0} {...(state === 'past' ? { c: 'dimmed' } : {})}>
                <Text size={isBig ? 'xl' : 'lg'} kind="strong">
                  {event.title}
                </Text>
                <Text size={isBig ? 'lg' : 'md'}>{timeOf(event)}</Text>
              </Stack>
              {state === 'now' ? <Badge size="lg">Now</Badge> : null}
              {event.id === next?.id ? (
                <Badge size="lg" tone="family">
                  Next
                </Badge>
              ) : null}
            </Group>
          );
        })}
      </Stack>
    </Tile>
  );
}

/**
The kid tile: the very next thing today, in the biggest type on the screen.
*/
export function WhatsNext({ events, now }: Pick<MyDayProperties, 'events' | 'now'>) {
  const next = nextOf(events, now);
  return (
    <Tile label="What's next" tone="dark" isRaised>
      <Stack gap="xs" flex={1} justify="center">
        <Title order={1} className={pick(classes, 'huge')}>
          {next ? next.title : 'All done'}
        </Title>
        <Title order={2}>{next ? `at ${clockOf(next.start)}` : 'Nothing else today'}</Title>
      </Stack>
    </Tile>
  );
}
