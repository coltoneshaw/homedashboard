import { Box, Divider, Group, Stack, UnstyledButton } from '@mantine/core';
import {
  IconCloud,
  IconCloudRain,
  IconCloudStorm,
  IconSnowflake,
  IconSun,
} from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { Tile } from '../layout/Tile';
import { useFitting } from '../layout/useFitting';
import { PersonDots } from '../people/PersonDots';
import classes from './WeekAhead.module.css';

type Sky = 'sun' | 'cloud' | 'rain' | 'snow' | 'storm';

interface DayWeather {
  sky: Sky;
  high: number;
  low: number;
}

interface AheadDay {
  date: string;
  /**
  "Mon"
  */
  weekday: string;
  /**
  14
  */
  day: number;
  isToday?: boolean;
  weather?: DayWeather;
  lines: readonly {
    id: string;
    text: string;
    colors: readonly string[];
    /**
    Who it is for when it is on two calendars: "Alex + Jo", in plain
    text after the title.
    */
    names?: string;
  }[];
}

interface AheadSpan {
  id: string;
  /**
  "Alex away"
  */
  title: string;
  color: string;
  /**
  The first and last day it covers, as YYYY-MM-DD. Days outside the week are clipped.
  */
  from: string;
  to: string;
}

interface WeekAheadProperties {
  /**
  Right now: the temperature, the sky in words, and anything to know ("Snow after 4").
  */
  now?: { temperature: number; sky: Sky; summary: string; note?: string };
  days: readonly AheadDay[];
  /**
  Things that last whole days, drawn as a bar across them: someone away, a holiday.
  */
  spans?: readonly AheadSpan[];
  /**
  The most lines a day gets, when there is room. A day that has more than
  fit says "+2 more" in place of the last line. Left out, a day shows as
  many as its room holds.
  */
  maxLines?: number;
  /**
  Opens the calendar full screen.
  */
  onOpen?: () => void;
  /**
  Called with a line's or a bar's id when it is pressed.
  */
  onPick?: (id: string) => void;
}

const skies = {
  sun: IconSun,
  cloud: IconCloud,
  rain: IconCloudRain,
  snow: IconSnowflake,
  storm: IconCloudStorm,
} as const;

/**
One day's things, as many as its column has room for. The rest are "+N more".
*/
function DayLines({
  lines,
  left,
  onPick,
  onOpen,
}: {
  lines: AheadDay['lines'];
  left: number;
  onPick?: (id: string) => void;
  onOpen?: () => void;
}) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    lines.map((line) => line.id).join('|'),
    true,
  );
  // With nowhere for "+N more" to lead, a day shows every line and its tile grows to hold them.
  const isFitting = onOpen !== undefined;
  const count = isFitting ? (shown ?? lines.length) : lines.length;
  const more = lines.length - count + left;
  return (
    <Stack gap={0} px="xs" ref={ref} className={pick(classes, isFitting ? 'lines' : 'allLines')}>
      {lines.slice(0, count).map((line) => (
        <Group
          key={line.id}
          gap="xs"
          wrap="nowrap"
          align="flex-start"
          {...(onPick && {
            component: UnstyledButton,
            onClick: () => {
              onPick(line.id);
            },
          })}
        >
          <PersonDots colors={line.colors} />
          <Stack gap={0} miw={0}>
            <Text size="sm" className={pick(classes, 'words')}>
              {line.text}
            </Text>
            {line.names === undefined ? null : (
              <Text size="xs" tone="quiet" className={pick(classes, 'words')}>
                {line.names}
              </Text>
            )}
          </Stack>
        </Group>
      ))}
      {more > 0 ? <MoreLine count={more} {...(onOpen ? { onOpen } : {})} /> : null}
    </Stack>
  );
}

/**
The weather and the week together: what it is like now, then seven days
with each day's forecast and what is on. Anything that lasts whole days,
like someone being away, is a bar across those days.
*/
export function WeekAhead({
  now,
  days,
  spans = [],
  maxLines,
  onOpen,
  onPick,
}: WeekAheadProperties) {
  const NowIcon = now ? skies[now.sky] : undefined;
  const columns = { '--week-days': String(days.length) };
  const bars = spans
    .map((span) => {
      const first = days.findIndex((day) => day.date >= span.from);
      const last = days.findLastIndex((day) => day.date <= span.to);
      return { ...span, start: first + 1, length: last - first + 1, isInWeek: first !== -1 };
    })
    .filter((bar) => bar.isInWeek && bar.length > 0);
  return (
    <Tile label="This week" isGrowing={onOpen === undefined} {...(onOpen ? { onOpen } : {})}>
      <Group gap="lg" wrap="nowrap" align="stretch" flex={1} mih={0}>
        {now && NowIcon ? (
          <>
            <Stack gap={0} justify="center" className={pick(classes, 'now')}>
              <Group gap="sm" wrap="nowrap" align="center">
                <Icon of={NowIcon} className={pick(classes, 'nowIcon')} />
                <Title order={1}>{now.temperature}°</Title>
              </Group>
              <Text kind="strong">{now.summary}</Text>
              {now.note ? <Text tone="quiet">{now.note}</Text> : null}
            </Stack>
            <Divider orientation="vertical" />
          </>
        ) : null}
        <Box className={pick(classes, 'scroll')}>
          <Stack gap="xs" className={pick(classes, 'week')} __vars={columns}>
            <Box className={pick(classes, 'row')}>
              {days.map((day) => {
                const SkyIcon = day.weather ? skies[day.weather.sky] : undefined;
                return (
                  <Panel
                    key={day.date}
                    kind={day.isToday ? 'accent' : 'lane'}
                    radius="sm"
                    px="sm"
                    py="xs"
                  >
                    <Stack gap={0}>
                      <Group gap="xs" wrap="nowrap" align="baseline">
                        <Title order={5}>{day.weekday}</Title>
                        <Text size="sm">{day.day}</Text>
                      </Group>
                      {SkyIcon && day.weather ? (
                        <Group gap="xs" wrap="nowrap">
                          <Icon
                            of={SkyIcon}
                            className={pick(classes, 'sky')}
                            label={day.weather.sky}
                          />
                          <Text size="sm" kind="strong">
                            {day.weather.high}°
                          </Text>
                          <Text size="sm" tone="quiet">
                            {day.weather.low}°
                          </Text>
                        </Group>
                      ) : null}
                    </Stack>
                  </Panel>
                );
              })}
            </Box>
            {bars.length > 0 ? (
              <Box className={pick(classes, 'row')}>
                {bars.map((bar) => {
                  const place = {
                    className: pick(classes, 'bar'),
                    __vars: {
                      '--bar-start': String(bar.start),
                      '--bar-length': String(bar.length),
                    },
                  };
                  const words = (
                    <Text size="sm" kind="strong" truncate>
                      {bar.title}
                    </Text>
                  );
                  return onPick ? (
                    <UnstyledButton
                      key={bar.id}
                      {...place}
                      onClick={() => {
                        onPick(bar.id);
                      }}
                    >
                      <Panel kind="fill" personColor={bar.color} radius="xl" px="sm">
                        {words}
                      </Panel>
                    </UnstyledButton>
                  ) : (
                    <Panel
                      key={bar.id}
                      kind="fill"
                      personColor={bar.color}
                      radius="xl"
                      px="sm"
                      {...place}
                    >
                      {words}
                    </Panel>
                  );
                })}
              </Box>
            ) : null}
            <Box className={pick(classes, 'row')} {...(onOpen ? { 'data-lines': true } : {})}>
              {days.map((day) => (
                <DayLines
                  key={day.date}
                  lines={maxLines === undefined ? day.lines : day.lines.slice(0, maxLines)}
                  left={maxLines === undefined ? 0 : Math.max(0, day.lines.length - maxLines)}
                  {...(onPick ? { onPick } : {})}
                  {...(onOpen ? { onOpen } : {})}
                />
              ))}
            </Box>
          </Stack>
        </Box>
      </Group>
    </Tile>
  );
}
