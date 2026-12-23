import { Box, Divider, Group, Stack, UnstyledButton } from '@mantine/core';
import {
  IconCloud,
  IconCloudRain,
  IconCloudStorm,
  IconSnowflake,
  IconSun,
} from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { Tile } from '../layout/Tile';
import { FitList } from '../lists/FitList';
import { spacingPx } from '../theme/tokens';
import { EventLine } from './EventLine';
import type { DayLine } from './EventLine';
import { useWidth } from './useWidth';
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
  /**
  What is on: dates that matter are drawn first, in their pale band.
  */
  lines: readonly DayLine[];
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
  The most lines a day gets on a tile that grows (no calendar to open); the
  rest are counted. A tile that opens the calendar shows what fits instead.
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
  /**
  Small controls at the end of the label row: adding an event.
  */
  actions?: ReactNode;
  /**
  Back, next and Today. In the label row beside the actions; under it on a
  narrow tile, so the label keeps its room.
  */
  nav?: ReactNode;
}

const skies = {
  sun: IconSun,
  cloud: IconCloud,
  rain: IconCloudRain,
  snow: IconSnowflake,
  storm: IconCloudStorm,
} as const;

/**
Dates that matter at the top of the day, then the rest in time order.
*/
function datesFirst(lines: readonly DayLine[]): DayLine[] {
  return lines.toSorted((a, b) => Number(b.kind !== undefined) - Number(a.kind !== undefined));
}

/**
One day's things in its column. Where the tile cannot grow they are a
FitList: whole lines, then "+N more" to the calendar. Where it grows (no
calendar to open) every line shows, up to `maxLines`, and the rest are
counted.
*/
function DayLines({
  lines,
  maxLines,
  onPick,
  onOpen,
}: {
  lines: AheadDay['lines'];
  maxLines: number | undefined;
  onPick?: (id: string) => void;
  onOpen?: (() => void) | undefined;
}) {
  if (onOpen) {
    return (
      <Box className={pick(classes, 'day')}>
        <FitList
          label="Events"
          noun="events"
          items={lines}
          keyOf={(line) => line.id}
          onMore={onOpen}
          isTight
        >
          {(line) => <EventLine line={line} size="sm" {...(onPick && { onPick })} />}
        </FitList>
      </Box>
    );
  }
  const shown = maxLines === undefined ? lines : lines.slice(0, maxLines);
  return (
    <Stack gap="calc(var(--mantine-spacing-xs) / 2)" px="xs" miw={0}>
      {shown.map((line) => (
        <EventLine key={line.id} line={line} size="sm" {...(onPick && { onPick })} />
      ))}
      {lines.length > shown.length ? <MoreLine count={lines.length - shown.length} /> : null}
    </Stack>
  );
}

interface AgendaRow {
  id: string;
  /**
  The day's name, on its first row only.
  */
  day?: AheadDay;
  line: DayLine;
}

/**
The week as one list, for a tile too narrow for seven columns: each day's
things in order, the day named on its first row. What lasts whole days is on
the first day of the week it covers, at the top. Days with nothing on are
left out.
*/
function agendaOf(days: readonly AheadDay[], spans: readonly AheadSpan[]): AgendaRow[] {
  // The first day of the week each span covers.
  const firstOf = (span: AheadSpan) =>
    days.find((day) => day.date >= span.from && day.date <= span.to)?.date;
  return days.flatMap((day) => {
    const starting = spans
      .filter((span) => firstOf(span) === day.date)
      .map((span) => ({ id: span.id, text: span.title, colors: [span.color] }));
    return [...starting, ...datesFirst(day.lines)].map((line, at) => ({
      id: `${day.date}:${line.id}`,
      line,
      ...(at === 0 && { day }),
    }));
  });
}

function DayName({ day }: { day: AheadDay }) {
  const SkyIcon = day.weather ? skies[day.weather.sky] : undefined;
  return (
    <Group gap="xs" wrap="nowrap" align="baseline">
      <Title order={5}>{day.weekday}</Title>
      <Text size="sm">{day.day}</Text>
      {SkyIcon && day.weather ? (
        <Group gap="xs" wrap="nowrap" align="center">
          <Icon of={SkyIcon} className={pick(classes, 'sky')} label={day.weather.sky} />
          <Text size="sm" kind="strong">
            {day.weather.high}°
          </Text>
        </Group>
      ) : null}
    </Group>
  );
}

function AgendaLine({
  row,
  onPick,
}: {
  row: AgendaRow;
  onPick?: ((id: string) => void) | undefined;
}) {
  return (
    <Box className={pick(classes, 'agendaRow')} mod={{ first: row.day !== undefined }}>
      <Box className={pick(classes, 'agendaDay')}>{row.day ? <DayName day={row.day} /> : null}</Box>
      <EventLine line={row.line} size="sm" {...(onPick && { onPick })} />
    </Box>
  );
}

/**
The week on a narrow tile: one list of what is on. Where the tile cannot
grow it is a FitList, whole rows and then "+N more" to the calendar.
*/
function Agenda({
  days,
  spans,
  onPick,
  onOpen,
}: {
  days: readonly AheadDay[];
  spans: readonly AheadSpan[];
  onPick?: ((id: string) => void) | undefined;
  onOpen?: (() => void) | undefined;
}) {
  const rows = agendaOf(days, spans);
  if (rows.length === 0) return <Text tone="quiet">Nothing on this week</Text>;
  if (!onOpen) {
    return (
      <Stack gap="xs">
        {rows.map((row) => (
          <AgendaLine key={row.id} row={row} onPick={onPick} />
        ))}
      </Stack>
    );
  }
  return (
    <FitList label="This week" noun="events" items={rows} keyOf={(row) => row.id} onMore={onOpen}>
      {(row) => <AgendaLine row={row} onPick={onPick} />}
    </FitList>
  );
}

/**
The narrowest a tile draws seven columns at: a day needs room for its words.
*/
const weekWidth = spacingPx.xl * 40;

/**
The weather and the week together: what it is like now, then seven days
with each day's forecast and what is on. Anything that lasts whole days,
like someone being away, is a bar across those days. On a tile too narrow
for seven columns the week is one list instead.
*/
export function WeekAhead({
  now,
  days,
  spans = [],
  maxLines,
  onOpen,
  onPick,
  actions,
  nav,
}: WeekAheadProperties) {
  const { reference, width } = useWidth<HTMLDivElement>();
  const isNarrow = width > 0 && width < weekWidth;
  const NowIcon = now ? skies[now.sky] : undefined;
  const columns = { '--week-days': String(days.length) };
  const bars = spans
    .map((span) => {
      const first = days.findIndex((day) => day.date >= span.from);
      const last = days.findLastIndex((day) => day.date <= span.to);
      return { ...span, start: first + 1, length: last - first + 1, isInWeek: first !== -1 };
    })
    .filter((bar) => bar.isInWeek && bar.length > 0);
  // Narrow, back and next go under the label, so the label keeps its room.
  const tools =
    nav === undefined || isNarrow ? (
      actions
    ) : (
      <Group gap="xs" wrap="nowrap">
        {nav}
        {actions}
      </Group>
    );
  const week = (
    <Stack
      gap="xs"
      className={pick(classes, 'week')}
      __vars={columns}
      mod={{ fits: onOpen !== undefined }}
    >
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
                    <Icon of={SkyIcon} className={pick(classes, 'sky')} label={day.weather.sky} />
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
              <Text size="sm" kind="strong" className={pick(classes, 'words')}>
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
            lines={datesFirst(day.lines)}
            maxLines={maxLines}
            onOpen={onOpen}
            {...(onPick ? { onPick } : {})}
          />
        ))}
      </Box>
    </Stack>
  );
  return (
    <Tile
      label="This week"
      isGrowing={onOpen === undefined}
      {...(onOpen ? { onOpen } : {})}
      {...(tools === undefined ? {} : { actions: tools })}
    >
      {isNarrow && nav !== undefined ? <Group justify="flex-end">{nav}</Group> : null}
      <Group ref={reference} gap="lg" wrap="nowrap" align="stretch" flex={1} mih={0} miw={0}>
        {now && NowIcon && !isNarrow ? (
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
        <Stack gap="xs" className={pick(classes, 'room')} mod={{ fits: onOpen !== undefined }}>
          {isNarrow ? <Agenda days={days} spans={spans} onPick={onPick} onOpen={onOpen} /> : week}
        </Stack>
      </Group>
    </Tile>
  );
}
