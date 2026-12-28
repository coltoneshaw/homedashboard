import { Group, Indicator, Stack, UnstyledButton } from '@mantine/core';
import { useCallback, useId, useLayoutEffect, useRef, useState } from 'react';
import { DayView } from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';
import { clockOfMinutes, clockText } from '@/lib/dates';
import { Panel } from '../base/Panel';
import { Dialog } from '../base/Dialog';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import { afterFonts } from '../layout/afterFonts';
import classes from './DaySchedule.module.css';

interface PersonEvent {
  id: string;
  title: string;
  /**
  Minutes after midnight.
  */
  start: number;
  end: number;
  /**
  A backdrop to the day, such as school: drawn plain, not in the person's color.
  */
  isBackdrop?: boolean;
  /**
  Where this column's part of an event on two calendars sits in the block
  across the people it is for: the first column writes the title and the
  names, the others carry the block on in their own color.
  */
  joined?: { place: 'start' | 'middle' | 'end'; names: string };
}

interface SchedulePerson {
  id: number;
  name: string;
  color: string;
  events: readonly PersonEvent[];
}

interface DayScheduleProperties {
  /**
  The day shown, as YYYY-MM-DD.
  */
  date: string;
  people: readonly SchedulePerson[];
  /**
  The hours the schedule covers, 24-hour: 7 and 21 for 7 in the morning to 9 at night.
  */
  fromHour: number;
  toHour: number;
  /**
  Minutes after midnight for the "now" line; leave out to hide it.
  */
  now?: number;
  /**
  Called with an event's id when it is pressed.
  */
  onPick?: (id: string) => void;
  /**
  Called with the minutes after midnight an empty hour starts at when it is
  tapped: adding an event then. Left out, the hours do nothing.
  */
  onAdd?: (minutes: number) => void;
}

const two = (value: number) => String(value).padStart(2, '0');
const clock = (minutes: number) => `${two(Math.floor(minutes / 60))}:${two(minutes % 60)}:00`;

/**
"5:00" from minutes after midnight, on the 12-hour clock.
*/
const reads = (minutes: number): string => clockOfMinutes(minutes).time;

/**
"9:30 AM to 10:30 AM".
*/
function span(event: PersonEvent): string {
  return `${clockText(event.start)} to ${clockText(event.end)}`;
}

/**
A way to the hours out of sight: a quiet strip across all the columns, "Earlier"
above the hours and "Later" below them, with the coral count (the tiles' own) of
the events waiting there at its end. It has its own row and never lies over an event.
*/
function Edge({
  word,
  events,
  controls,
  onPress,
}: {
  word: string;
  events: number;
  /**
  The id of the box of hours it scrolls.
  */
  controls: string;
  onPress: () => void;
}) {
  return (
    <UnstyledButton
      data-more
      aria-controls={controls}
      className={pick(classes, 'edge')}
      aria-label={
        events > 0 ? `${word}, ${String(events)} ${events === 1 ? 'event' : 'events'}` : word
      }
      onClick={onPress}
    >
      <Panel kind="lane" radius="sm" px="sm" className={pick(classes, 'edgeFill')}>
        <Text size="sm" tone="quiet">
          {word}
        </Text>
        <Indicator inline color="coral" label={events} disabled={events <= 0}>
          <span className={pick(classes, 'edgeEnd')} />
        </Indicator>
      </Panel>
    </UnstyledButton>
  );
}

/**
The clock down the side and in the "now" pill: "7" on the hour, "2:40" between.
*/
function hourLabel(value: string): string {
  const [hours = '0', minutes = '0'] = value.slice(11, 16).split(':', 2);
  const at = Number(hours) * 60 + Number(minutes);
  return at % 60 === 0 ? String(Math.floor(at / 60) % 12 || 12) : reads(at);
}

/**
An hour or more has room for two lines; anything shorter gets one.
*/
const roomyMinutes = 60;

/*
The height of an hour, in rem: less than the floor is not a block anyone can
read, and past the ceiling a roomy tile only spreads the day thin. Between the
two the day takes exactly the room its tile has; at the floor it scrolls.
*/
const floorRem = 1.25;
const ceilingRem = 4.5;

/**
A column narrower than this, in rem, is a phone's: it cannot write a title and
its time on one line, so an hour gets the taller floor: room for the title on two lines and
the time under it. The day then scrolls, as it does at any floor.
*/
const narrowRem = 6;
const narrowFloorRem = 3.4;

/**
How tall an hour is, in pixels, when the hours share `room`: the box less the
names over them and what Mantine draws besides them.
*/
function hourFor(room: number, hours: number, rem: number, column: number): number {
  const floor = column < narrowRem * rem ? narrowFloorRem : floorRem;
  return Math.min(ceilingRem * rem, Math.max(floor * rem, Math.floor(room / hours)));
}

/**
The root font size in pixels: the wall's rem grows with the screen.
*/
function remOf(): number {
  return Number(getComputedStyle(document.documentElement).fontSize.replace('px', '')) || 16;
}

function isClipped(part: Element | null): boolean {
  return (
    part !== null &&
    (part.scrollHeight > part.clientHeight + 1 || part.scrollWidth > part.clientWidth + 1)
  );
}

/**
A word wider than its line: words wrap whole, so one that is still too wide does not read.
*/
function isTooWide(part: Element | null): boolean {
  return [...(part?.querySelectorAll('[data-words]') ?? [])].some(
    (line) => line.scrollWidth > line.clientWidth + 1,
  );
}

const NONE: Record<string, number> = {};

/**
A way to write an event in its block: a number is the title's first words, that many.
*/
type Form = 'full' | 'two' | 'wrapped' | 'line' | 'title' | number | 'dots' | 'bare';

/**
The ways to write an event, roomiest first: the title and its time, the title
alone, then fewer and fewer of its first words, then the title on one line
cut with dots, and last a plain block in the person's color. An event whose words do not read whole in its block is
written the next way down. Its block is always drawn, at its time.
*/
function formsOf(event: PersonEvent): readonly Form[] {
  const isShort = event.end - event.start < roomyMinutes;
  const roomy: Form[] = isShort ? ['line', 'title'] : ['two', 'wrapped', 'line', 'title'];
  const first: Form[] =
    event.joined?.place === 'start' ? ['full', 'two', 'wrapped', 'line', 'title'] : roomy;
  const count = event.title.split(' ').length;
  const fewer = Array.from({ length: count - 1 }, (_, index) => count - 1 - index);
  return [...first, ...fewer, 'dots', 'bare'];
}

/**
The way an event is written now, from how far down it has gone.
*/
function formOf(event: PersonEvent, way: number): Form {
  const forms = formsOf(event);
  return forms[Math.min(way, forms.length - 1)] ?? 'bare';
}

/**
What an event says in its block, in whole words, never split inside a word.
Only when its first word is wider than the block is the title cut, with dots.
*/
function EventWords({ event, form }: { event: PersonEvent; form: Form }) {
  if (form === 'bare') return null;
  if (form === 'dots') {
    // Not data-words: the dots are the way it fits, not a word too wide.
    return (
      <Text size="xs" kind="strong" lh="xs" truncate="end" data-dots>
        {event.title}
      </Text>
    );
  }
  if (typeof form === 'number') {
    return (
      <Text size="xs" kind="strong" lh="xs" className={pick(classes, 'words')} data-words>
        {event.title.split(' ').slice(0, form).join(' ')}
      </Text>
    );
  }
  if (form === 'title') {
    return (
      <Text size="xs" kind="strong" lh="xs" className={pick(classes, 'words')} data-words>
        {event.title}
      </Text>
    );
  }
  if (form === 'line') {
    return (
      <Text size="xs" kind="strong" lh="xs" className={pick(classes, 'words')} data-words>
        {`${event.title} ${reads(event.start)}`}
      </Text>
    );
  }
  if (form === 'wrapped') {
    return (
      <Stack gap={0}>
        <Text size="xs" kind="strong" lh="xs" className={pick(classes, 'words')} data-words>
          {event.title}
        </Text>
        <Text size="xs" lh="xs" className={pick(classes, 'words')} data-words>
          {reads(event.start)}
        </Text>
      </Stack>
    );
  }
  const when = `${reads(event.start)} to ${reads(event.end)}`;
  return (
    <Stack gap={0}>
      <Text size="sm" kind="strong" lh="xs" className={pick(classes, 'words')} data-words>
        {event.title}
      </Text>
      <Text size="xs" lh="xs" className={pick(classes, 'words')} data-words>
        {when}
      </Text>
      {form === 'full' && event.joined ? (
        <Text size="xs" lh="xs" className={pick(classes, 'words')} data-words>
          {event.joined.names}
        </Text>
      ) : null}
    </Stack>
  );
}

/**
How wide an event must be to read, in rem: side by side, overlapping events
each keep at least this much of their column.
*/
const readableRem = 6;

/**
How many events side by side the narrowest column holds, each still readable.
*/
function roomOf(box: HTMLElement): number {
  const lane = box.querySelector(':scope [data-person]:last-child > :last-child');
  return Math.max(1, Math.floor((lane?.clientWidth ?? 0) / (remOf() * readableRem)));
}

/**
Overlapping events sit side by side while each still reads, `room` at once
at most. Past that, an event that would squeeze in is left out and counted
as a count on the person's face, which lists them.
*/
function foldOf(
  events: readonly PersonEvent[],
  room: number,
): { kept: PersonEvent[]; left: number } {
  const kept: PersonEvent[] = [];
  let ends: number[] = [];
  let left = 0;
  const sorted = events.toSorted((a, b) => a.start - b.start || b.end - a.end);
  for (const event of sorted) {
    if (event.isBackdrop) {
      kept.push(event);
      continue;
    }
    ends = ends.filter((end) => end > event.start);
    if (ends.length < room) {
      kept.push(event);
      ends.push(event.end);
    } else left += 1;
  }
  return { kept, left };
}

/**
What a "2 more" stands for: the events a column could not draw, in time order.
*/
function hiddenOf(person: SchedulePerson, shown: readonly PersonEvent[]): PersonEvent[] {
  return person.events
    .filter((event) => !event.isBackdrop && !shown.includes(event))
    .toSorted((a, b) => a.start - b.start);
}

/**
The events a column could not draw, whole, in a dialog: each one opens as its
own block would.
*/
function MoreDialog({
  person,
  hidden,
  onPick,
  onClose,
}: {
  person: SchedulePerson;
  hidden: readonly PersonEvent[];
  onPick: ((id: string) => void) | undefined;
  onClose: () => void;
}) {
  return (
    <Dialog opened onClose={onClose} title={`${person.name}'s day`} centered>
      <Stack gap="sm">
        {hidden.map((event) => {
          const words = (
            <Stack gap={0}>
              <Text size="sm" kind="strong">
                {event.title}
              </Text>
              <Text size="sm" tone="quiet">
                {span(event)}
              </Text>
            </Stack>
          );
          return onPick ? (
            <UnstyledButton
              key={event.id}
              className={pick(classes, 'moreEvent')}
              onClick={() => {
                onClose();
                onPick(event.id);
              }}
            >
              {words}
            </UnstyledButton>
          ) : (
            <div key={event.id}>{words}</div>
          );
        })}
      </Stack>
    </Dialog>
  );
}

/**
Everyone's day, a column each, with the clock running down the side. Each
column is Mantine's DayView, so a chip is exactly as tall as the event is
long. The hours take the room the tile has, between a floor and a ceiling;
at the floor the hours scroll under the names, starting at now, and fade at
the foot while there is more below. Every event keeps its block at its time:
words that do not fit whole are written shorter, down to a plain block, and
the block is named whole. Only overlaps a column cannot hold side by side
are counted on the person's face ("+2"), which lists them.
*/
export function DaySchedule({
  date,
  people,
  fromHour,
  toHour,
  now,
  onPick,
  onAdd,
}: DayScheduleProperties) {
  const signature = `${date}|${people
    .map((person) =>
      [person.id, ...person.events.map((event) => `${event.id}${event.start}${event.end}`)].join(
        ',',
      ),
    )
    .join('|')}`;
  const root = useRef<HTMLDivElement>(null);
  // How far down each event has gone, by person and event; past its last way it is out.
  const [state, setState] = useState<{ signature: string; ways: Record<string, number> }>({
    signature,
    ways: {},
  });
  const ways = state.signature === signature ? state.ways : NONE;
  // The height of an hour in pixels: the day takes the room its tile has.
  const [hour, setHour] = useState<number>();
  // How many overlapping events a column holds side by side and still reads.
  const [room, setRoom] = useState(1);
  // What is out of sight where the hours are scrolled to: hours, and events in them, above and below.
  const [out, setOut] = useState({ isAbove: false, isBelow: false, above: 0, below: 0 });
  // How far the hours start under the box's top (the names), measured with the hour.
  const lead = useRef(0);
  // The person whose left-out events are open.
  const [opened, setOpened] = useState<number>();
  const size = useRef('');
  // The frame holds the hours and the strips: its height does not change when a strip comes or goes.
  const frame = useRef<HTMLDivElement>(null);
  // The box of hours the strips scroll, named for them and for a screen reader.
  const hoursId = useId();
  // The box and day the hours were last scrolled to now for.
  const scrolled = useRef('');
  const hours = toHour - fromHour;
  // Its identity is what the effects below follow: it changes only with the hours or the events.
  const readBelow = useCallback(() => {
    const box = root.current;
    if (!box || hour === undefined) return;
    // An hour is out of sight when its label is cut: under the names at the top, past the box at the foot.
    // Only the labels that are drawn count: the other columns' labels have no box.
    const labels = [
      ...box.querySelectorAll<HTMLElement>(':scope .mantine-DayView-dayViewSlotLabel'),
    ].filter((label) => label.getBoundingClientRect().height > 0);
    const names = box.querySelector<HTMLElement>(':scope [data-person] > :first-child');
    const first = labels.at(0) ?? null;
    const last = labels.at(-1) ?? null;
    // A page with no layout (a test's) has no label to measure: what is scrolled is what is hidden.
    const isDrawn = first !== null;
    const cut = {
      above:
        isDrawn && names
          ? names.getBoundingClientRect().bottom - first.getBoundingClientRect().top
          : Infinity,
      below:
        isDrawn && last
          ? last.getBoundingClientRect().bottom - box.getBoundingClientRect().bottom
          : Infinity,
    };
    const hidden = {
      above: box.scrollTop,
      below: box.scrollHeight - box.clientHeight - box.scrollTop,
    };
    const minutes = (pixels: number) => (pixels / hour) * 60;
    const top = fromHour * 60 + minutes(box.scrollTop);
    const foot = fromHour * 60 + minutes(box.scrollTop + box.clientHeight - lead.current);
    const all = people.flatMap((person) => person.events);
    setOut({
      isAbove: hidden.above > 1 && cut.above > 1,
      isBelow: hidden.below > 1 && cut.below > 1,
      above: all.filter((event) => event.end <= top).length,
      below: all.filter((event) => event.start >= foot).length,
    });
  }, [people, hour, fromHour]);
  const scrollTo = (place: 'top' | 'foot') => {
    const box = root.current;
    if (!box) return;
    box.scrollTo({ top: place === 'top' ? 0 : box.scrollHeight, behavior: 'instant' });
  };
  useLayoutEffect(() => {
    const box = root.current;
    if (!box) return undefined;
    setRoom(roomOf(box));
    const holder = frame.current ?? box;
    const observer = new ResizeObserver(() => {
      const next = `${box.clientWidth}x${holder.clientHeight}`;
      if (next === size.current) return;
      size.current = next;
      setRoom(roomOf(box));
      setState({ signature, ways: {} });
    });
    observer.observe(box);
    observer.observe(holder);
    const stop = afterFonts(() => {
      setState({ signature, ways: {} });
    });
    return () => {
      observer.disconnect();
      stop();
    };
  }, [signature]);
  // The hours fit the room: what is drawn besides them is measured, and the rest is shared out.
  useLayoutEffect(() => {
    const box = root.current;
    // The last column has no hour labels beside it: its width is a lane's.
    const day = box?.querySelector<HTMLElement>(':scope [data-person]:last-child > :last-child');
    const slot = day?.querySelector('.mantine-DayView-dayViewSlot');
    if (!box || !day || !slot || box.clientHeight === 0) return;
    const above = day.getBoundingClientRect().top - box.getBoundingClientRect().top + box.scrollTop;
    lead.current = above;
    const drawn = slot.getBoundingClientRect().height;
    const chrome = day.getBoundingClientRect().height - drawn * hours;
    const next = hourFor(box.clientHeight - above - chrome, hours, remOf(), day.clientWidth);
    if (hour === undefined || Math.abs(next - hour) >= 1) setHour(next);
    readBelow();
    // At the floor the hours scroll: they start an hour before now, once for each box and day.
    const key = `${signature}|${size.current}|${String(hour)}`;
    if (hour === undefined || scrolled.current === key) return;
    scrolled.current = key;
    const isScrolling = box.scrollHeight > box.clientHeight + 1;
    box.scrollTop =
      isScrolling && now !== undefined ? Math.max(0, ((now - fromHour * 60) / 60 - 1) * hour) : 0;
    readBelow();
    // Again whenever the box, the day or what sits over the hours (the count) may have changed.
  }, [hours, hour, signature, now, fromHour, ways, room, readBelow]);
  // The top strip moves the box's top edge as it comes and goes: the hours are scrolled by as much,
  // so what was in sight (the now line) stays where it was.
  const boxTop = useRef<number | null>(null);
  useLayoutEffect(() => {
    const box = root.current;
    if (!box) return;
    const top = box.getBoundingClientRect().top;
    if (boxTop.current !== null && Math.abs(top - boxTop.current) >= 1) {
      box.scrollTop += top - boxTop.current;
    }
    boxTop.current = top;
  }, [out.isAbove]);
  useLayoutEffect(() => {
    const box = root.current;
    if (!box) return;
    const next = { ...ways };
    let isChanged = false;
    for (const column of box.querySelectorAll<HTMLElement>('[data-person]')) {
      for (const chip of column.querySelectorAll<HTMLElement>('[data-event-id]')) {
        // A plain block is the last way, and stays.
        if (chip.dataset['bare'] !== undefined) continue;
        // The block's words are cut by the block or by the frame inside it.
        const frame = chip.firstElementChild;
        const isCut = isClipped(chip) || isClipped(frame) || isTooWide(frame);
        const words = frame?.firstElementChild;
        const isTall =
          (words?.getBoundingClientRect().height ?? 0) >
          (frame?.getBoundingClientRect().height ?? Infinity) + 1;
        if (!isCut && !isTall) continue;
        const key = `${column.dataset['person']}:${chip.dataset['eventId']}`;
        next[key] = (next[key] ?? 0) + 1;
        isChanged = true;
      }
    }
    if (isChanged) setState({ signature, ways: next });
  }, [ways, signature, hour]);
  const columns = people.map((person) => {
    const { kept: shown, left } = foldOf(person.events, room);
    return { person, shown, left };
  });
  const open = columns.find((column) => column.person.id === opened);

  return (
    <Stack gap="xs" className={pick(classes, 'frame')} ref={frame}>
      {out.isAbove ? (
        <Edge
          word="Earlier"
          events={out.above}
          controls={hoursId}
          onPress={() => {
            scrollTo('top');
          }}
        />
      ) : null}
      <Group
        gap="xs"
        wrap="nowrap"
        align="flex-start"
        className={pick(classes, 'root')}
        id={hoursId}
        ref={root}
        onScroll={readBelow}
      >
        {columns.map(({ person, shown, left }, index) => {
          const events: ScheduleEventData[] = shown.map((event) => ({
            id: event.id,
            title: event.title,
            start: `${date} ${clock(event.start)}`,
            end: `${date} ${clock(event.end)}`,
            color: person.color,
            variant: 'filled',
            display: event.isBackdrop ? 'background' : 'default',
            ...(event.joined && { payload: { place: event.joined.place } }),
          }));
          return (
            <Stack
              key={person.id}
              gap="xs"
              className={pick(classes, 'person')}
              data-first={index === 0 || undefined}
              data-person={person.id}
            >
              <Stack gap={0} align="center" className={pick(classes, 'who')}>
                {left > 0 ? (
                  <UnstyledButton
                    aria-label={`${String(left)} more for ${person.name}`}
                    onClick={() => {
                      setOpened(person.id);
                    }}
                  >
                    <Indicator color="coral" size="lg" label={`+${String(left)}`}>
                      <PersonAvatar name={person.name} color={person.color} size="lg" />
                    </Indicator>
                  </UnstyledButton>
                ) : (
                  <PersonAvatar name={person.name} color={person.color} size="lg" />
                )}
                <Title order={4}>{person.name}</Title>
              </Stack>
              <DayView
                date={date}
                events={events}
                startTime={clock(fromHour * 60)}
                endTime={clock(toHour * 60)}
                slotLabelFormat={hourLabel}
                // In pixels as measured, not scaled again by the wall's size.
                {...(hour !== undefined && {
                  vars: () => ({ dayView: { '--day-view-slot-height': `${String(hour)}px` } }),
                })}
                withCurrentTimeIndicator={now !== undefined}
                // The time is written once, by the hours; the other columns carry the line on.
                withCurrentTimeBubble={index === 0}
                {...(now !== undefined && {
                  getTimeSlotProps: ({ end }: { end: string }) =>
                    end <= `${date} ${clock(now)}` ? { 'data-past': true } : {},
                })}
                {...((onPick ?? onAdd) && {
                  // A still picture unless something can be pressed.
                  mode: 'default' as const,
                })}
                {...(onPick && {
                  onEventClick: (event) => {
                    onPick(String(event.id));
                  },
                })}
                {...(onAdd && {
                  onTimeSlotClick: ({ slotStart }) => {
                    const [hour = 0, minute = 0] = slotStart
                      .slice(11, 16)
                      .split(':', 2)
                      .map(Number);
                    onAdd(hour * 60 + minute);
                  },
                })}
                {...(now === undefined ? {} : { getCurrentTime: () => `${date} ${clock(now)}` })}
                renderEvent={(event, properties) => {
                  const place = (event.payload as { place?: string } | undefined)?.place;
                  const source = shown.find((candidate) => candidate.id === event.id);
                  const isPast = now !== undefined && source !== undefined && source.end <= now;
                  const isBare =
                    source !== undefined &&
                    formOf(source, ways[`${person.id}:${source.id}`] ?? 0) === 'bare';
                  // The whole of it, whatever the block has room to show.
                  const name = source
                    ? `${source.title}, ${person.name}, ${span(source)}`
                    : event.title;
                  return (
                    <UnstyledButton
                      {...properties}
                      aria-label={name}
                      {...(isPast && { 'data-past': true })}
                      {...(isBare && { 'data-bare': true })}
                      {...(place && { 'data-joined': place })}
                    />
                  );
                }}
                renderEventBody={(event) => {
                  const source = shown.find((candidate) => candidate.id === event.id);
                  if (!source) return event.title;
                  return (
                    <EventWords
                      event={source}
                      form={formOf(source, ways[`${person.id}:${source.id}`] ?? 0)}
                    />
                  );
                }}
              />
            </Stack>
          );
        })}
        {open ? (
          <MoreDialog
            person={open.person}
            hidden={hiddenOf(open.person, open.shown)}
            onPick={onPick}
            onClose={() => {
              setOpened(undefined);
            }}
          />
        ) : null}
      </Group>
      {out.isBelow ? (
        <Edge
          word="Later"
          events={out.below}
          controls={hoursId}
          onPress={() => {
            scrollTo('foot');
          }}
        />
      ) : null}
    </Stack>
  );
}
