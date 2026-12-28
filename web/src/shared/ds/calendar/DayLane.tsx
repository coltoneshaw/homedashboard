import type { ComponentProps, CSSProperties, KeyboardEvent, ReactNode } from 'react';
import { rem } from '@mantine/core';
import {
  CurrentTimeIndicator,
  DayView,
  ScheduleBackgroundEvent,
  ScheduleEvent,
} from '@mantine/schedule';
import type { ScheduleEventData } from '@mantine/schedule';
import { pick } from '../internal/pick';
import { schedulePx } from '../theme/tokens';
import theme from '../theme/components/DayView.module.css';
import classes from './DaySchedule.module.css';

/**
What a lane places: minutes after midnight.
*/
export interface LaneEvent {
  id: string;
  title: string;
  start: number;
  end: number;
  isBackdrop?: boolean;
  joined?: { place: string };
}

interface DayLaneProperties {
  date: string;
  events: readonly LaneEvent[];
  color: string;
  fromHour: number;
  toHour: number;
  /**
  The height of an hour in pixels, as measured; the wall's own until then.
  */
  hour: number | undefined;
  now: number | undefined;
  /**
  Only the first column writes the hours down its side and the time in the now line.
  */
  isFirst: boolean;
  clock: (minutes: number) => string;
  label: (value: string) => string;
  onPick?: ((id: string) => void) | undefined;
  onAdd?: ((minutes: number) => void) | undefined;
  renderEvent: NonNullable<ComponentProps<typeof ScheduleEvent>['renderEvent']>;
  renderEventBody: (event: ScheduleEventData) => ReactNode;
}

interface Placed {
  event: LaneEvent;
  column: number;
  width: number;
  offset: number;
}

const isOverlapping = (a: LaneEvent, b: LaneEvent) => a.start < b.end && b.start < a.end;

/**
Overlapping events side by side, as Mantine's day view lays them: each takes
the first column free at its time and widens to the next column taken.
*/
function placeOf(events: readonly LaneEvent[]): Placed[] {
  const columns: LaneEvent[][] = [];
  const placed = events
    .toSorted((a, b) => a.start - b.start || b.end - b.start - (a.end - a.start))
    .map((event) => {
      let column = 0;
      while (columns[column]?.some((other) => isOverlapping(other, event))) column += 1;
      (columns[column] ??= []).push(event);
      return { event, column, width: 100, offset: 0 };
    });
  for (const one of placed) {
    const direct = placed.filter((other) => other !== one && isOverlapping(other.event, one.event));
    let last = one.column;
    for (const other of direct) {
      last = Math.max(last, other.column);
      for (const next of placed) {
        if (next !== other && isOverlapping(next.event, other.event))
          last = Math.max(last, next.column);
      }
    }
    const total = last + 1;
    const taken = Math.min(
      total,
      ...direct.filter((other) => other.column > one.column).map((other) => other.column),
    );
    one.width = ((taken - one.column) / total) * 100;
    one.offset = (one.column * 100) / total;
  }
  return placed;
}

/**
The arrow keys go up and down the hours, as in Mantine's day view.
*/
function stepHours(event: KeyboardEvent<HTMLButtonElement>) {
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  const hour = event.currentTarget;
  const next = event.key === 'ArrowDown' ? hour.nextElementSibling : hour.previousElementSibling;
  if (!(next instanceof HTMLButtonElement)) return;
  event.preventDefault();
  next.focus();
}

/**
One person's hours: the lane is one box with the hours over shaded by one
background, and only the events are drawn on it. It wears Mantine's day view
classes, so it looks the same as one; the hours are buttons only when an
empty hour adds.
*/
export function DayLane({
  date,
  events,
  color,
  fromHour,
  toHour,
  hour,
  now,
  isFirst,
  clock,
  label,
  onPick,
  onAdd,
  renderEvent,
  renderEventBody,
}: DayLaneProperties) {
  const from = fromHour * 60;
  const to = toHour * 60;
  const hours = toHour - fromHour;
  const percent = (minutes: number) =>
    ((Math.min(Math.max(minutes, from), to) - from) / (to - from)) * 100;
  const inDay = events.filter((event) => event.start < to && event.end > from);
  const data = (event: LaneEvent): ScheduleEventData => ({
    id: event.id,
    title: event.title,
    start: `${date} ${clock(event.start)}`,
    end: `${date} ${clock(event.end)}`,
    color,
    variant: 'filled',
    display: event.isBackdrop ? 'background' : 'default',
    ...(event.joined && { payload: { place: event.joined.place } }),
  });
  const mode = onPick || onAdd ? 'default' : 'static';
  // The hours wholly over are shaded, as many as have ended by now.
  const over = now === undefined ? 0 : Math.min(hours, Math.max(0, Math.floor((now - from) / 60)));
  const lane = {
    height: `calc(var(--slot-height) * ${String(hours)})`,
    ...(over > 0 && {
      backgroundImage: `linear-gradient(to bottom, var(--day-lane-over) calc(var(--slot-height) * ${String(over)}), transparent 0)`,
    }),
  };

  return (
    <div
      className={`${pick(DayView.classes, 'dayView')} ${pick(theme, 'dayView')}`}
      style={
        {
          '--day-view-slot-height': hour === undefined ? rem(schedulePx.hour) : `${String(hour)}px`,
          '--day-view-radius': 'var(--mantine-radius-sm)',
        } as CSSProperties
      }
      data-day
    >
      <div className={pick(DayView.classes, 'dayViewScrollArea')}>
        <div className={pick(DayView.classes, 'dayViewInner')}>
          {isFirst ? (
            <div className={pick(DayView.classes, 'dayViewSlotLabels')}>
              {Array.from({ length: hours }, (_, index) => (
                <div
                  key={index}
                  className={`${pick(DayView.classes, 'dayViewSlotLabel')} ${pick(theme, 'dayViewSlotLabel')}`}
                  data-hour-label
                >
                  {label(`${date} ${clock(from + index * 60)}`)}
                </div>
              ))}
            </div>
          ) : null}
          <div
            className={`${pick(DayView.classes, 'dayViewSlots')} ${pick(theme, 'dayViewSlots')}`}
          >
            <div
              className={`${pick(DayView.classes, 'dayViewTimeSlots')} ${pick(classes, 'lane')}`}
              style={lane}
              data-lane
            >
              {inDay
                .filter((event) => event.isBackdrop)
                .map((event) => (
                  <ScheduleBackgroundEvent
                    key={event.id}
                    event={data(event)}
                    renderEvent={renderEvent}
                    renderEventBody={renderEventBody}
                    className={`${pick(DayView.classes, 'dayViewBackgroundEvent')} ${pick(theme, 'dayViewBackgroundEvent')}`}
                    style={{
                      top: `${String(percent(event.start))}%`,
                      bottom: `${String(100 - percent(event.end))}%`,
                      minHeight: 'var(--wall-hairline)',
                      width: '100%',
                    }}
                  />
                ))}
              {placeOf(inDay.filter((event) => !event.isBackdrop)).map(
                ({ event, column, width, offset }) => {
                  const top = percent(event.start);
                  return (
                    <ScheduleEvent
                      key={event.id}
                      __staticSelector="DayView"
                      event={data(event)}
                      radius="sm"
                      autoSize
                      mode={mode}
                      renderEvent={renderEvent}
                      renderEventBody={renderEventBody}
                      {...(onPick && {
                        onClick: () => {
                          onPick(event.id);
                        },
                      })}
                      style={{
                        top: `${String(top)}%`,
                        height: `${String(percent(event.end) - top)}%`,
                        insetInlineStart: `${String(offset)}%`,
                        width: `${String(width)}%`,
                        position: 'absolute',
                        '--event-z-index': column + 3,
                      }}
                    />
                  );
                },
              )}
              {now === undefined ? null : (
                <CurrentTimeIndicator
                  __staticSelector="DayView"
                  startOffset="calc(var(--day-view-slot-labels-width) * -1)"
                  endOffset="0%"
                  topOffset="0%"
                  timeBubbleStartOffset={`calc(var(--day-view-slot-labels-width) * -1 + ${String(schedulePx.bubbleInset)}px)`}
                  currentTimeFormat={label}
                  withTimeBubble={isFirst}
                  withThumb={!isFirst}
                  startTime={clock(from)}
                  endTime={clock(to)}
                  intervalMinutes={60}
                  getCurrentTime={() => `${date} ${clock(now)}`}
                />
              )}
              {onAdd
                ? Array.from({ length: hours }, (_, index) => {
                    const start = from + index * 60;
                    return (
                      <button
                        key={index}
                        type="button"
                        className={`${pick(DayView.classes, 'dayViewSlot')} ${pick(classes, 'slot')}`}
                        aria-label={`Time slot ${clock(start)} - ${clock(start + 60)}`}
                        tabIndex={index === 0 ? 0 : -1}
                        data-slot
                        onKeyDown={stepHours}
                        onClick={() => {
                          onAdd(start);
                        }}
                      />
                    );
                  })
                : null}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
