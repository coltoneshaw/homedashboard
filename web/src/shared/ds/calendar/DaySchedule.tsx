import { Group, Stack, UnstyledButton } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import { DayView } from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';
import { Button } from '../base/Button';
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
function reads(minutes: number): string {
  const hour = Math.floor(minutes / 60) % 12;
  return `${hour === 0 ? 12 : hour}:${two(minutes % 60)}`;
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
How tall an hour is, in pixels, when the hours share `room`: the box less the
names over them and what Mantine draws besides them.
*/
function hourFor(room: number, hours: number, rem: number): number {
  return Math.min(ceilingRem * rem, Math.max(floorRem * rem, Math.floor(room / hours)));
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

/*
The most ways down any event has (see formsOf).
*/
const lastWay = 4;

type Form = 'full' | 'two' | 'line' | 'title';

/**
The ways to write an event, roomiest first, down to its title alone. An event
that does not read whole in its block is written the next way down, and past
the last it is left out and counted in the "+N" under its person's name.
*/
function formsOf(event: PersonEvent): readonly Form[] {
  if (event.joined?.place === 'start') return ['full', 'two', 'line', 'title'];
  return event.end - event.start < roomyMinutes ? ['line', 'title'] : ['two', 'line', 'title'];
}

/**
What an event says in its block, in whole words: nothing is cut with dots or split inside a word.
*/
function EventWords({ event, form }: { event: PersonEvent; form: Form }) {
  const when = `${reads(event.start)} to ${reads(event.end)}`;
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
in the "+N more" under the name.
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
What a "+N more" stands for: the events a column could not draw, in time order.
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
                {`${reads(event.start)} to ${reads(event.end)}`}
              </Text>
            </Stack>
          );
          return onPick ? (
            <UnstyledButton
              key={event.id}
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
the foot while there is more below. Every chip reads whole: one that does
not fit its block is written shorter, and one that still does not is
counted in the "+N" under the name, which lists them.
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
  // Whether the hours run past the box's foot from where they are scrolled to.
  const [isMoreBelow, setIsMoreBelow] = useState(false);
  // The person whose left-out events are open.
  const [opened, setOpened] = useState<number>();
  const size = useRef('');
  // The box and day the hours were last scrolled to now for.
  const scrolled = useRef('');
  const hours = toHour - fromHour;
  const readBelow = () => {
    const box = root.current;
    if (!box) return;
    setIsMoreBelow(box.scrollTop + box.clientHeight < box.scrollHeight - 1);
  };
  useLayoutEffect(() => {
    const box = root.current;
    if (!box) return undefined;
    setRoom(roomOf(box));
    const observer = new ResizeObserver(() => {
      const next = `${box.clientWidth}x${box.clientHeight}`;
      if (next === size.current) return;
      size.current = next;
      setRoom(roomOf(box));
      setState({ signature, ways: {} });
    });
    observer.observe(box);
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
    const day = box?.querySelector<HTMLElement>(':scope [data-person] > :last-child');
    const slot = day?.querySelector('.mantine-DayView-dayViewSlot');
    if (!box || !day || !slot || box.clientHeight === 0) return;
    const above = day.getBoundingClientRect().top - box.getBoundingClientRect().top + box.scrollTop;
    const drawn = slot.getBoundingClientRect().height;
    const chrome = day.getBoundingClientRect().height - drawn * hours;
    const next = hourFor(box.clientHeight - above - chrome, hours, remOf());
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
    // Again whenever the box, the day or what sits over the hours (the "+N") may have changed.
  }, [hours, hour, signature, now, fromHour, ways, room]);
  useLayoutEffect(() => {
    const box = root.current;
    if (!box) return;
    const next = { ...ways };
    let isChanged = false;
    for (const column of box.querySelectorAll<HTMLElement>('[data-person]')) {
      for (const chip of column.querySelectorAll<HTMLElement>('[data-event-id]')) {
        // The block's words are cut by the block or by the frame inside it.
        const frame = chip.firstElementChild;
        const isCut = isClipped(chip) || isClipped(frame) || isTooWide(frame);
        const words = frame?.firstElementChild;
        const isTall =
          (words?.getBoundingClientRect().height ?? 0) >
          (frame?.getBoundingClientRect().height ?? Infinity) + 1;
        if (!isCut && !isTall) continue;
        const key = `${column.dataset['person']}:${chip.dataset['eventId']}`;
        // Every way has been tried: an event with nowhere to be counted stays as it is.
        if ((next[key] ?? 0) >= lastWay) continue;
        next[key] = (next[key] ?? 0) + 1;
        isChanged = true;
      }
    }
    if (isChanged) setState({ signature, ways: next });
  }, [ways, signature, hour]);
  const columns = people.map((person) => {
    const { kept, left } = foldOf(person.events, room);
    const shown = kept.filter(
      (event) => (ways[`${person.id}:${event.id}`] ?? 0) < formsOf(event).length,
    );
    return { person, shown, left: left + kept.length - shown.length };
  });
  const open = columns.find((column) => column.person.id === opened);

  const isCounting = columns.some((column) => column.left > 0);
  return (
    <Group
      gap="xs"
      wrap="nowrap"
      align="flex-start"
      className={pick(classes, 'root')}
      ref={root}
      mod={{ more: isMoreBelow }}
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
              <PersonAvatar name={person.name} color={person.color} size="lg" />
              <Title order={4}>{person.name}</Title>
              {isCounting ? (
                <div className={pick(classes, 'more')}>
                  {left > 0 ? (
                    <Button
                      kind="soft"
                      size="compact-sm"
                      fullWidth
                      className={pick(classes, 'moreButton')}
                      aria-label={`${String(left)} more for ${person.name}`}
                      onClick={() => {
                        setOpened(person.id);
                      }}
                    >
                      {`+${String(left)}`}
                    </Button>
                  ) : null}
                </div>
              ) : null}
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
                  const [hour = 0, minute = 0] = slotStart.slice(11, 16).split(':', 2).map(Number);
                  onAdd(hour * 60 + minute);
                },
              })}
              {...(now === undefined ? {} : { getCurrentTime: () => `${date} ${clock(now)}` })}
              renderEvent={(event, properties) => {
                const place = (event.payload as { place?: string } | undefined)?.place;
                const source = shown.find((candidate) => candidate.id === event.id);
                const isPast = now !== undefined && source !== undefined && source.end <= now;
                // The whole of it, whatever the block has room to show.
                const name = source
                  ? `${source.title}, ${person.name}, ${reads(source.start)} to ${reads(source.end)}`
                  : event.title;
                return (
                  <UnstyledButton
                    {...properties}
                    aria-label={name}
                    {...(isPast && { 'data-past': true })}
                    {...(place && { 'data-joined': place })}
                  />
                );
              }}
              renderEventBody={(event) => {
                const source = shown.find((candidate) => candidate.id === event.id);
                if (!source) return event.title;
                const forms = formsOf(source);
                const form =
                  forms[Math.min(ways[`${person.id}:${source.id}`] ?? 0, forms.length - 1)];
                return form ? <EventWords event={source} form={form} /> : null;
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
  );
}
