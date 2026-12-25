import { Box, Flex, Group, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconSunrise, IconSunset } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Icon, Text, tileSpan, Title, useDropsWhenCut } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { clampPercent } from '@/lib/math';
import {
  addDays,
  clockOfMinutes,
  daysBetween,
  longDay,
  weekdayName,
  weekdayOf,
  weekdayShort,
} from '@/lib/dates';
import classes from './ClockTile.module.css';
import { daylightFrom, sampleDaylight, useSun } from './daylight';
import type { Daylight } from './daylight';

/**
What a parent sets on a clock tile.
*/
export interface ClockSettings {
  hours: '12' | '24';
  showSeconds: boolean;
  showDate: boolean;
}

/**
What `useNow` says.
*/
type Now = ReturnType<typeof useNow>;

const pad = (value: number) => String(value).padStart(2, '0');

/**
"7:18 am" or "07:18", from minutes after midnight.
*/
function clockWords(minutes: number, hours: '12' | '24') {
  const h = Math.floor(minutes / 60) % 24;
  const m = pad(minutes % 60);
  return hours === '24' ? { time: `${pad(h)}:${m}`, period: '' } : clockOfMinutes(minutes);
}

/**
"6 hr 40 min".
*/
function duration(minutes: number) {
  const hr = Math.floor(minutes / 60);
  return `${hr} hr ${minutes % 60} min`;
}

/**
Seconds tick on this screen's own clock: seconds are the same in every zone,
and only a tile showing them asks.
*/
function useSeconds(isOn: boolean) {
  // eslint-disable-next-line no-restricted-syntax -- seconds are the same in every zone
  const [seconds, setSeconds] = useState(() => new Date().getSeconds());
  useEffect(() => {
    if (!isOn) return;
    const timer = setInterval(() => {
      // eslint-disable-next-line no-restricted-syntax -- seconds are the same in every zone
      setSeconds(new Date().getSeconds());
    }, 1000);
    return () => {
      clearInterval(timer);
    };
  }, [isOn]);
  return pad(seconds);
}

function DaylightBar({
  daylight,
  now,
  hours,
}: {
  daylight: Daylight;
  now: number;
  hours: '12' | '24';
}) {
  const span = daylight.sunset - daylight.sunrise;
  const through = clampPercent(((now - daylight.sunrise) / span) * 100);
  const left = Math.max(0, daylight.sunset - Math.max(now, daylight.sunrise));
  const rise = clockWords(daylight.sunrise, hours);
  const set = clockWords(daylight.sunset, hours);
  return (
    <Stack gap="xs" w="100%">
      <Group gap="xs" wrap="nowrap">
        <Icon of={IconSunrise} />
        <Text size="sm">{`${rise.time} ${rise.period}`.trim()}</Text>
        <Box style={{ flex: 1 }}>
          <Box
            className={classes['track']}
            role="progressbar"
            aria-label="How much of the daylight has passed"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={Math.round(through)}
          >
            <Box className={classes['fill']} __vars={{ '--through': `${through}%` }} />
          </Box>
        </Box>
        <Icon of={IconSunset} />
        <Text size="sm">{`${set.time} ${set.period}`.trim()}</Text>
      </Group>
      <Text size="sm" tone="quiet">
        {left > 0 ? `Daylight left: ${duration(left)}` : 'The sun has set'}
      </Text>
    </Stack>
  );
}

/**
The clock has an opinion: the time is the hero, and each step up adds what
the day needs. Wide adds the full date; tall adds the daylight; three across
and two down adds the month with today marked.
*/
function ClockFace({
  now,
  daylight,
  size,
  settings,
}: {
  now: Now;
  daylight: Daylight | null;
  size: TileSize;
  settings: ClockSettings;
}) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  const span = tileSpan(size);
  const cols = isPhone ? 1 : span.cols;
  const { rows } = span;
  const seconds = useSeconds(settings.showSeconds && cols >= 2);
  const isRow = rows === 1 && cols >= 3;
  // A tile with less height than its face gives up whole things: the daylight, then the date, then a size of the time.
  const { ref, level } = useDropsWhenCut<HTMLDivElement>(
    `${size}/${String(settings.showDate)}/${String(settings.showSeconds)}/${String(daylight !== null)}`,
    3,
  );
  const big =
    ([52, 84, 112, 140][Math.min(cols, 4) - 1] ?? 52) * (isRow ? 0.65 : 1) * (level >= 3 ? 0.7 : 1);
  const { time, period } = clockWords(now.minutes, settings.hours);
  const hasDay = settings.showDate && (cols >= 2 || rows >= 2) && level < 2;
  const hasMonth = cols >= 3 && rows >= 2 && settings.showDate;
  const year = now.today.slice(0, 4);
  const monthStart = `${now.today.slice(0, 8)}01`;
  const monthDays = Array.from({ length: 31 }, (_, index) => addDays(monthStart, index)).filter(
    (day) => day.startsWith(now.today.slice(0, 7)),
  );
  const firstWeekday = weekdayOf(monthStart) - 1;
  const [, monthAndDay = ''] = longDay(now.today).split(', ', 2);
  const monthName = monthAndDay.split(' ', 1).join('');
  const toChristmas = daysBetween(now.today, `${year}-12-25`);
  const dayOfYear = daysBetween(`${year}-01-01`, now.today) + 1;
  const shortMonthDay = monthAndDay;
  return (
    <Flex ref={ref} gap="xl" flex={1} mih={0} wrap="nowrap" align="stretch">
      <Flex
        direction={isRow ? 'row' : 'column'}
        gap={isRow ? 'xl' : 'xs'}
        justify="center"
        align={isRow ? 'center' : 'flex-start'}
        wrap="nowrap"
        style={{ flex: hasMonth ? '0 0 50%' : 1 }}
      >
        <Group gap="xs" align="baseline" wrap="nowrap">
          <Title order={1} fz={big} lh={1}>
            {time}
            {settings.showSeconds && cols >= 2 ? `:${seconds}` : ''}
          </Title>
          {period ? (
            <Text size={cols >= 3 ? 'xl' : 'md'} tone="quiet">
              {period}
            </Text>
          ) : null}
        </Group>
        {hasDay ? (
          <Stack gap={0}>
            <Text kind="strong" size={cols >= 3 ? 'xl' : 'lg'}>
              {weekdayName(now.today)}
            </Text>
            <Text tone="quiet" size={cols >= 3 ? 'lg' : 'md'}>
              {shortMonthDay}
            </Text>
          </Stack>
        ) : null}
        {!hasDay && settings.showDate && level < 2 ? (
          <Text size="sm" tone="quiet">
            {weekdayShort(now.today)} {shortMonthDay}
          </Text>
        ) : null}
        {daylight && isRow && level < 1 ? (
          <Box style={{ flex: 1 }}>
            <DaylightBar daylight={daylight} now={now.minutes} hours={settings.hours} />
          </Box>
        ) : null}
        {daylight && rows >= 2 && level < 1 ? (
          <Box mt="sm" w="100%">
            <DaylightBar daylight={daylight} now={now.minutes} hours={settings.hours} />
          </Box>
        ) : null}
        {hasMonth ? (
          <Text tone="quiet">
            Day {dayOfYear}
            {toChristmas > 0 && toChristmas < 60
              ? ` · Christmas in ${toChristmas} day${toChristmas === 1 ? '' : 's'}`
              : ''}
          </Text>
        ) : null}
      </Flex>
      {hasMonth ? (
        <Stack gap="xs" style={{ flex: 1 }} justify="center">
          <Text kind="label">{monthName}</Text>
          <SimpleGrid cols={7} spacing="xs" role="grid" aria-label={`${monthName} ${year}`}>
            {['M', 'T', 'W', 'T', 'F', 'S', 'S'].map((letter, index) => (
              <Text key={`h${index}`} size="xs" tone="quiet" ta="center">
                {letter}
              </Text>
            ))}
            {Array.from({ length: firstWeekday }, (_, index) => (
              <Box key={`b${index}`} />
            ))}
            {monthDays
              .map((date) => Number(date.slice(8)))
              .map((day) => (
                <Text
                  key={day}
                  size="sm"
                  ta="center"
                  tone={day === Number(now.today.slice(8)) ? 'plain' : 'quiet'}
                  {...(day === Number(now.today.slice(8)) ? { kind: 'strong' as const } : {})}
                  aria-current={day === Number(now.today.slice(8)) ? 'date' : undefined}
                  style={
                    day === Number(now.today.slice(8))
                      ? {
                          background: 'var(--mantine-primary-color-filled)',
                          color: 'var(--mantine-color-white)',
                          borderRadius: 999,
                        }
                      : undefined
                  }
                >
                  {day}
                </Text>
              ))}
          </SimpleGrid>
        </Stack>
      ) : null}
    </Flex>
  );
}

/**
The clock tile: the household's time, from the server's clock.
*/
export function ClockTile({ settings, size }: WidgetProperties<ClockSettings>) {
  const now = useNow();
  const query = useSun();
  return (
    <WidgetTile label="Clock" query={query}>
      {(sun) => (
        <ClockFace
          now={now}
          daylight={daylightFrom(sun, now.timezone)}
          size={size}
          settings={settings}
        />
      )}
    </WidgetTile>
  );
}

/**
The moment the gallery draws: five past ten on Monday the 14th, which needs no
server.
*/
const sampleNow: Now = {
  today: '2026-12-14',
  date: 'Monday, December 14',
  time: '10:05',
  period: 'am',
  minutes: 605,
  at: Date.UTC(2026, 11, 14, 16, 5),
  timezone: 'America/Chicago',
  isSample: true,
};

/**
The clock tile with the sample day, for the gallery.
*/
export function ClockPreview() {
  return (
    <WidgetTile label="Clock">
      <ClockFace
        now={sampleNow}
        daylight={sampleDaylight}
        size="2x2"
        settings={{ hours: '12', showSeconds: false, showDate: true }}
      />
    </WidgetTile>
  );
}
