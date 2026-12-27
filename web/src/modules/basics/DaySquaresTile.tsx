import { Group, Stack } from '@mantine/core';
import { addDays, daysBetween, weekdayOf } from '@/lib/dates';
import type { OutputAsk } from '@/lib/wire';
import { followedMetric, useFamily, useFollowed, useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { BigNumber, DaySquares, Text, tileSpan, writeNumber } from '@/shared/ds';
import { levelsOf, monthOf } from './daySquareLevels';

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

const SPAN_WORDS: Readonly<Record<NonNullable<OutputAsk['window']>, string>> = {
  today: 'today',
  week: 'this week',
  month: 'this month',
  year: 'this year',
};

/**
A number day by day: the span's total, and a square for each day, darker
the more there was. One row draws this week; taller, a month span draws the
month. Later days are thin marks. Two columns wide, what the server says
about the days sits beside the total. The squares keep their shades when the
numbers are hidden; the total hides.
*/
export function DaySquaresTile({ settings, size }: WidgetProperties<DaySquaresSettings>) {
  const followed = useFollowed(settings.follow);
  const { today } = useNow();
  const metric = followedMetric(followed);
  const name = settings.title.trim() || (metric?.name ?? 'Day squares');
  const ask = typeof settings.follow === 'string' ? undefined : settings.follow;
  const who = useFamily().people.find((person) => person.id === ask?.personId);
  const whose = who ? { hint: who.name, owner: { color: who.color } } : {};
  const { cols, rows } = tileSpan(size);
  const isMonth = ask?.window === 'month' && rows > 1;
  const span = ask?.window === undefined ? '' : SPAN_WORDS[ask.window];
  const dayOfMonth = Number(today.slice(8, 10));
  const monday = addDays(today, 1 - weekdayOf(today));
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
      {({ reading }) => {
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
      }}
    </WidgetTile>
  );
}
