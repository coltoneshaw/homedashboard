import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import type { FitnessDay } from '@/lib/wire';
import { WEEKDAYS, weekdayOf } from '@/lib/dates';
import { Icon, Text, pick } from '@/shared/ds';
import { dayState, dayWords, kindIcon, kindWord } from './kinds';
import { milesText, workoutDetail, workoutName } from './fitnessWords';
import classes from './WeekStrip.module.css';
import { useWeightUnit } from './fitnessSettings';

const LETTERS = ['M', 'T', 'W', 'T', 'F', 'S', 'S'] as const;

function weekdayIndex(day: FitnessDay): number {
  return weekdayOf(day.day) - 1;
}

/**
The word under a done day: a run's miles, or the kind.
*/
function doneWord(day: FitnessDay): string {
  const run = day.workouts.find((workout) => workout.kind === 'run');
  if (run?.hundredthMiles !== undefined) return milesText(run.hundredthMiles);
  const first = day.workouts[0];
  return first ? kindWord(first.kind) : '';
}

function DayCircle({ day }: { day: FitnessDay }) {
  const state = dayState(day);
  const planned = day.planned[0];
  return (
    <Box
      className={pick(classes, 'circle')}
      data-state={state}
      data-today={day.isToday || undefined}
    >
      {state === 'done' ? <Icon of={IconCheck} size="md" /> : null}
      {state === 'planned' && planned !== undefined ? (
        <Icon of={kindIcon(planned)} size="md" />
      ) : null}
    </Box>
  );
}

/**
Seven circles, Monday first: filled when something was done, a ring with the
kind's picture when something is still planned, faint when nothing is.
Today is ringed. With `words`, a done day says its miles or its kind under it.
*/
export function WeekStrip({
  days,
  words = false,
}: {
  days: readonly FitnessDay[];
  words?: boolean;
}) {
  return (
    <Box className={pick(classes, 'strip')} role="list" aria-label="This week">
      {days.map((day) => {
        const index = weekdayIndex(day);
        return (
          <Box
            key={day.day}
            className={pick(classes, 'day')}
            role="listitem"
            aria-label={dayWords(day, WEEKDAYS.long[index] ?? '')}
          >
            <Text
              component="span"
              className={pick(classes, 'letter')}
              data-today={day.isToday || undefined}
              aria-hidden
            >
              {LETTERS[index]}
            </Text>
            <DayCircle day={day} />
            {words ? (
              <Text
                component="span"
                size="xs"
                tone="quiet"
                className={pick(classes, 'word')}
                aria-hidden
              >
                {dayState(day) === 'done' ? doneWord(day) : ' '}
              </Text>
            ) : null}
          </Box>
        );
      })}
    </Box>
  );
}

/**
The week as the tile has room for it: a column a day, or the seven circles
on a narrow tile, as on a phone.
*/
export function WeekFit({
  days,
  onOpen,
}: {
  days: readonly FitnessDay[];
  onOpen?: (id: number) => void;
}) {
  return (
    <Box className={pick(classes, 'week')}>
      <Box className={pick(classes, 'wide')}>
        <WeekColumns days={days} {...(onOpen && { onOpen })} />
      </Box>
      <Box className={pick(classes, 'narrow')}>
        <WeekStrip days={days} words />
      </Box>
    </Box>
  );
}

/**
The whole week, a column a day: each session done with its numbers, each
still planned as its kind, and "Rest" on a day with nothing planned.
*/
function WeekColumns({
  days,
  onOpen,
}: {
  days: readonly FitnessDay[];
  onOpen?: (id: number) => void;
}) {
  const unit = useWeightUnit();
  return (
    <Box className={pick(classes, 'columns')} role="list" aria-label="This week">
      {days.map((day) => {
        const index = weekdayIndex(day);
        const state = dayState(day);
        return (
          <Stack
            key={day.day}
            className={pick(classes, 'column')}
            data-state={state}
            data-today={day.isToday || undefined}
            role="listitem"
            aria-label={dayWords(day, WEEKDAYS.long[index] ?? '')}
          >
            <Group justify="space-between" wrap="nowrap" gap="xs" aria-hidden>
              <Text kind="strong" size="sm" className={pick(classes, 'line')}>
                {day.isToday ? 'Today' : WEEKDAYS.short[index]}
              </Text>
              <Text size="xs" tone="quiet">
                {String(Number(day.day.slice(8)))}
              </Text>
            </Group>
            {day.workouts.map((workout) => {
              const session = (
                <Stack gap={0} miw={0} aria-hidden>
                  <Group gap="xs" wrap="nowrap" miw={0} align="flex-start">
                    <Icon of={kindIcon(workout.kind)} size="xs" tone="active" />
                    <Text kind="strong" size="sm" className={pick(classes, 'wrap')}>
                      {workoutName(workout)}
                    </Text>
                  </Group>
                  <Text size="xs" tone="quiet" className={pick(classes, 'wrap')}>
                    {workoutDetail(workout, unit)}
                  </Text>
                </Stack>
              );
              return onOpen ? (
                <UnstyledButton
                  key={workout.id}
                  className={pick(classes, 'press')}
                  aria-label={`${workoutName(workout)}, ${WEEKDAYS.long[index] ?? ''}`}
                  onClick={() => {
                    onOpen(workout.id);
                  }}
                >
                  {session}
                </UnstyledButton>
              ) : (
                <Box key={workout.id}>{session}</Box>
              );
            })}
            {state === 'planned'
              ? day.planned.map((kind) => (
                  <Group key={kind} gap="xs" wrap="nowrap" miw={0} aria-hidden>
                    <Icon of={kindIcon(kind)} size="xs" tone="quiet" />
                    <Text size="sm" className={pick(classes, 'line')}>
                      {kindWord(kind)}
                    </Text>
                  </Group>
                ))
              : null}
            {state === 'rest' ? (
              <Text size="xs" tone="quiet" mt="auto" aria-hidden>
                Rest
              </Text>
            ) : null}
          </Stack>
        );
      })}
    </Box>
  );
}
