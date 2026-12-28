import { Group, Stack } from '@mantine/core';
import { addDays, daysBetween, weekdayOf } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { OutputAsk } from '@/lib/wire';
import { followedMetric, useFamily, useFollowed, useNow, WidgetTile } from '@/shared/board';
import type { MetricReading, WidgetProperties } from '@/shared/board';
import { BigNumber, DaySquares, Text, tileSpan, writeNumber } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { levelsOf, monthOf } from './daySquareLevels';
import { SPAN_WORDS } from './spanWords';

/**
Any number another module keeps, a day at a time.
*/
export interface DaySquaresSettings {
  /**
  Left empty, the tile is named after what it is linked to.
  */
  title: string;
  /**
  The output it asks for day by day, or '' before one is picked.
  */
  follow: string | OutputAsk;
}

/**
A number day by day: the span's total, and a square for each day, darker
the more there was. One row draws this week; taller, a month span draws the
month. Later days are thin marks. Two columns wide, what the server says
about the days sits beside the total. The squares keep their shades when the
numbers are hidden; the total hides.
*/
export function DaySquaresTile({ settings, size }: WidgetProperties<DaySquaresSettings>) {
  const followed = useFollowed(settings.follow);
  const metric = followedMetric(followed);
  const name = settings.title.trim() || (metric?.name ?? 'Day squares');
  const ask = typeof settings.follow === 'string' ? undefined : settings.follow;
  const who = useFamily().people.find((person) => person.id === ask?.personId);
  const whose = who ? { hint: who.name, owner: { color: who.color } } : {};
  const { today } = useNow();
  return (
    <WidgetTile
      label={name}
      {...whose}
      followed={followed}
      ifUnlinked={
        <Text tone="quiet" size="sm">
          Pick a number
        </Text>
      }
    >
      {({ reading }) => (
        <DaySquaresFace
          name={name}
          reading={reading}
          size={size}
          window={ask?.window}
          day={today}
        />
      )}
    </WidgetTile>
  );
}

/**
The squares and the total, from a reading: the tile and its gallery picture
draw the same thing.
*/
function DaySquaresFace({
  name,
  reading,
  size,
  window,
  day: today,
}: {
  name: string;
  reading: MetricReading;
  size: TileSize;
  window: OutputAsk['window'] | undefined;
  /**
  The day drawn as today.
  */
  day: Day;
}) {
  const { cols, rows } = tileSpan(size);
  const isMonth = window === 'month' && rows > 1;
  const span = window === undefined ? '' : SPAN_WORDS[window];
  const dayOfMonth = Number(today.slice(8, 10));
  const monday = addDays(today, 1 - weekdayOf(today));
  const { big, small } = writeNumber(reading);
  const month = monthOf(today);
  const levels = isMonth
    ? levelsOf(reading.days ?? [], month.first, month.length)
    : levelsOf(reading.days ?? [], monday, 7);
  // What the server says about the days, where there is room beside the total.
  const facts = cols > 1 ? (reading.facts ?? []).slice(0, rows > 1 ? 3 : 2) : [];
  return (
    <Stack flex={1} gap="xs" justify="space-between" mih={0}>
      <Group justify="space-between" wrap="nowrap" align="flex-start" gap="md">
        <BigNumber layout="beside" big={big} small={`${small} ${span}`.trim()} />
        {facts.length > 0 ? (
          <Stack gap={0} align="flex-end" miw={0}>
            {facts.map((fact) => (
              <Text key={fact} size="sm" truncate="end">
                {fact}
              </Text>
            ))}
          </Stack>
        ) : null}
      </Group>
      <DaySquares
        {...(isMonth
          ? {}
          : {
              span: 'week' as const,
              from: dayOfMonth - daysBetween(monday, today),
              isAcrossMonths: true,
            })}
        month={today}
        passedDays={dayOfMonth}
        today={dayOfMonth}
        levels={levels}
        label={`${name}, each day ${isMonth ? 'this month' : 'this week'}`}
      />
    </Stack>
  );
}

/**
What the gallery shows: a made-up week of workouts, all seven days drawn.
*/
export function DaySquaresPreview({ size }: { size: TileSize }) {
  // A fixed made-up week: the gallery never asks the server, not even for the clock.
  const monday = '2027-01-04';
  const sunday = addDays(monday, 6);
  const counts = [1, 0, 2, 1, 0, 1, 0];
  const days = counts.map((value, index) => ({ on: addDays(monday, index), value }));
  const reading: MetricReading = {
    percent: 0,
    value: counts.reduce((sum, value) => sum + value, 0),
    unit: { kind: 'count', one: 'workout', many: 'workouts' },
    days,
  };
  return (
    <WidgetTile label="Workouts">
      <DaySquaresFace name="Workouts" reading={reading} size={size} window="week" day={sunday} />
    </WidgetTile>
  );
}
