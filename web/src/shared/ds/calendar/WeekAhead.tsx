import { Box, Divider, Group, Stack, UnstyledButton } from '@mantine/core';
import {
  IconCloud,
  IconCloudRain,
  IconCloudStorm,
  IconSnowflake,
  IconSun,
} from '@tabler/icons-react';
import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { MoreLine } from '../layout/MoreLine';
import { moreWords } from '../layout/moreWords';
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
  Back, next and Today. In the label row beside the actions; under it on the
  narrowest tile (a phone), so the label keeps its room.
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
  name,
  lines,
  maxLines,
  onPick,
  onOpen,
  onHidden,
}: {
  /**
  The day, for a screen reader: "Wed 23".
  */
  name: string;
  lines: AheadDay['lines'];
  maxLines: number | undefined;
  onPick?: (id: string) => void;
  onOpen?: (() => void) | undefined;
  /**
  How many of the day's lines are left out, for its heading to show.
  */
  onHidden?: (count: number) => void;
}) {
  if (onOpen) {
    return (
      <Box className={pick(classes, 'day')}>
        <FitList
          label={`Events on ${name}`}
          noun={`events on ${name}`}
          short={{ one: 'event', many: 'events' }}
          items={lines}
          keyOf={(line) => line.id}
          onMore={onOpen}
          {...(onHidden ? { onHidden } : {})}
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
  /**
  What is on. Left out, the day has nothing on.
  */
  line?: DayLine;
}

/**
The week as one list, for a tile too narrow for seven columns: every day in
order, named on its first row, with what lasts whole days at the top of each
day it covers, then the day's things. A day with nothing on says so.
*/
function agendaOf(days: readonly AheadDay[], spans: readonly AheadSpan[]): AgendaRow[] {
  return days.flatMap((day): AgendaRow | AgendaRow[] => {
    const covering = spans
      .filter((span) => span.from <= day.date && span.to >= day.date)
      .map((span) => ({ id: span.id, text: span.title, colors: [span.color] }));
    const lines = [...covering, ...datesFirst(day.lines)];
    if (lines.length === 0) return { id: day.date, day };
    return lines.map((line, at) => ({
      id: `${day.date}:${line.id}`,
      line,
      ...(at === 0 && { day }),
    }));
  });
}

/**
A day's heading says how many of its lines did not fit, where a "+N more" under
them would take a row: a tap opens what holds them all, as that line did.
*/
function DayMore({ count, name, onOpen }: { count: number; name: string; onOpen: () => void }) {
  const words = moreWords(count, name);
  return (
    <UnstyledButton
      onClick={onOpen}
      aria-label={words.said}
      className={`${pick(press, 'hit')} ${pick(classes, 'dayMore')}`}
    >
      <Text size="sm" kind="strong">
        {words.mark}
      </Text>
    </UnstyledButton>
  );
}

function DayName({ day }: { day: AheadDay }) {
  const SkyIcon = day.weather ? skies[day.weather.sky] : undefined;
  return (
    <Panel kind={day.isToday ? 'accent' : 'lane'} radius="sm" px="xs">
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
    </Panel>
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
    <Box className={pick(classes, 'agendaRow')}>
      <Box className={pick(classes, 'agendaDay')}>{row.day ? <DayName day={row.day} /> : null}</Box>
      {row.line ? (
        <EventLine line={row.line} size="sm" {...(onPick && { onPick })} />
      ) : (
        <Text size="sm" tone="quiet">
          Nothing on
        </Text>
      )}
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
    <FitList
      label="This week"
      noun="entries this week"
      items={rows}
      keyOf={(row) => row.id}
      onMore={onOpen}
    >
      {(row) => <AgendaLine row={row} onPick={onPick} />}
    </FitList>
  );
}

/**
The narrowest a tile draws seven columns at: a day needs room for its words.
*/
const weekWidth = spacingPx.xl * 40;

/**
The narrowest a tile keeps back and next beside its label and actions.
*/
const navWidth = spacingPx.xl * 28;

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
  const { reference, box: group, width } = useWidth<HTMLDivElement>();
  const weekBox = useRef<HTMLDivElement>(null);
  // How many of each day's lines are left out, by date, for its heading.
  const [hidden, setHidden] = useState<Record<string, number>>({});
  // The week needs room for a day's first line and its "+N more". A tile too short for that
  // (this height, these events) shows the agenda instead: whole rows and "+N more".
  const [isShort, setIsShort] = useState(false);
  const needs = useRef({ key: '', height: 0, tried: 0 });
  const key = `${days.map((day) => day.lines.map((line) => line.id).join(',')).join('|')}/${String(spans.length)}`;
  const isNarrow = (width > 0 && width < weekWidth) || isShort;
  const isWide = width > 0 && width >= weekWidth;
  useLayoutEffect(() => {
    if (!group || onOpen === undefined) return undefined;
    const check = () => {
      if (needs.current.key !== key) {
        needs.current = { key, height: 0, tried: 0 };
        setIsShort(false);
      }
      if (isShort) {
        // Back to the week only for a tile taller than the one that sent it away
        // (measured as the agenda): the week and the agenda can draw the tile
        // at different heights, and comparing across them flips for ever.
        if (
          group.clientHeight >= needs.current.height &&
          group.clientHeight > needs.current.tried
        ) {
          needs.current.tried = group.clientHeight;
          setIsShort(false);
        }
        return;
      }
      const box = weekBox.current;
      if (!box) return;
      const over = box.scrollHeight - box.clientHeight;
      if (over <= 1) return;
      needs.current = { key, height: group.clientHeight + over, tried: needs.current.tried };
      setIsShort(true);
    };
    check();
    // The lists settle their rows after a draw, so look again once they have.
    let second = 0;
    const first = requestAnimationFrame(() => {
      second = requestAnimationFrame(check);
    });
    const observer = new ResizeObserver(check);
    observer.observe(group);
    return () => {
      cancelAnimationFrame(first);
      cancelAnimationFrame(second);
      observer.disconnect();
    };
  }, [key, isShort, isWide, onOpen, group]);
  const isNavBelow = width > 0 && width < navWidth;
  const NowIcon = now ? skies[now.sky] : undefined;
  const columns = { '--week-days': String(days.length) };
  const bars = spans
    .map((span) => {
      const first = days.findIndex((day) => day.date >= span.from);
      const last = days.findLastIndex((day) => day.date <= span.to);
      return { ...span, start: first + 1, length: last - first + 1, isInWeek: first !== -1 };
    })
    .filter((bar) => bar.isInWeek && bar.length > 0);
  // On the narrowest tile back and next go under the label, so the label keeps its room.
  const tools =
    nav === undefined || isNavBelow ? (
      actions
    ) : (
      <Group gap="xs" wrap="nowrap">
        {nav}
        {actions}
      </Group>
    );
  // The day row, the bar row and the lines sit close: the room is the lines'.
  const week = (
    <Stack
      ref={weekBox}
      gap={0}
      className={pick(classes, 'week')}
      __vars={columns}
      mod={{ fits: onOpen !== undefined }}
    >
      <Box className={pick(classes, 'row')}>
        {days.map((day) => {
          const SkyIcon = day.weather ? skies[day.weather.sky] : undefined;
          return (
            <Box key={day.date} className={pick(classes, 'dayCell')}>
              <Panel
                kind={day.isToday ? 'accent' : 'lane'}
                radius="sm"
                className={pick(classes, 'dayHead')}
                py="calc(var(--mantine-spacing-xs) / 2)"
              >
                <Stack gap={0}>
                  <Group gap="0 var(--mantine-spacing-xs)" align="baseline">
                    <Title order={5}>{day.weekday}</Title>
                    <Text size="sm">{day.day}</Text>
                    {onOpen && (hidden[day.date] ?? 0) > 0 ? (
                      <DayMore
                        count={hidden[day.date] ?? 0}
                        name={`${day.weekday} ${String(day.day)}`}
                        onOpen={onOpen}
                      />
                    ) : null}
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
            </Box>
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
            name={`${day.weekday} ${String(day.day)}`}
            lines={datesFirst(day.lines)}
            maxLines={maxLines}
            onOpen={onOpen}
            onHidden={(count) => {
              setHidden((was) => (was[day.date] === count ? was : { ...was, [day.date]: count }));
            }}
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
      {isNavBelow && nav !== undefined ? <Group justify="flex-end">{nav}</Group> : null}
      <Group ref={reference} gap="lg" wrap="nowrap" align="stretch" flex={1} mih={0} miw={0}>
        {now && NowIcon && (isWide || width === 0) ? (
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
