import { Box } from '@mantine/core';
import { useEffect, useRef } from 'react';
import { pick, Text } from '@/shared/ds';
import { DAY_NAMES, hourText, isHourOn, paintHour } from './schedule';
import classes from './WeekGridPainter.module.css';

const HOURS = Array.from({ length: 24 }, (_, hour) => hour);

function cellOf(element: EventTarget | null): { day: number; hour: number } | undefined {
  const cell = element instanceof Element ? element.closest<HTMLElement>('[data-day]') : null;
  const day = Number(cell?.dataset['day']);
  const hour = Number(cell?.dataset['hour']);
  return cell && Number.isSafeInteger(day) && Number.isSafeInteger(hour)
    ? { day, hour }
    : undefined;
}

interface WeekGridPainterProperties {
  /**
  Seven masks, Monday first: bit 0 of a mask is 00:00 to 01:00.
  */
  hours: readonly number[];
  onChange: (hours: number[]) => void;
}

/**
One week as a grid, days across and hours down, painted with a finger or a
pointer: press a square and drag, and every square it crosses becomes what
the first one was turned into (lit squares go dark, dark ones light). A day's
name turns the whole day on or off, an hour's name that hour on every day. A
keyboard presses a square to turn it over. Shown in the household's time.
*/
export function WeekGridPainter({ hours, onChange }: WeekGridPainterProperties) {
  // What a drag paints, set by the square it began on; nothing while no drag.
  const painting = useRef<boolean>(undefined);
  // A finger scrolls the grid and taps a square; a pointer or pen also paints by dragging.
  const dragPainted = useRef(false);
  const scroller = useRef<HTMLDivElement>(null);
  const head = useRef<HTMLDivElement>(null);
  // Opens at the first hour that is lit, so a parent does not hunt for it.
  useEffect(() => {
    const first = HOURS.find((hour) => DAY_NAMES.some((_, day) => isHourOn(hours, day, hour)));
    const rowOf = (hour: number) =>
      scroller.current?.querySelector<HTMLElement>(`[data-hour="${CSS.escape(String(hour))}"]`);
    const cell = first === undefined ? undefined : rowOf(first);
    const top = rowOf(0);
    // Where the first hour sits when the grid is at its top is just under the days, whole.
    if (cell && top && scroller.current)
      scroller.current.scrollTop = cell.offsetTop - top.offsetTop;
    // Only on opening: painting must not move the grid under the hand.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  const apply = (at: { day: number; hour: number } | undefined) => {
    const isOn = painting.current;
    if (at === undefined || isOn === undefined || isHourOn(hours, at.day, at.hour) === isOn) return;
    onChange(paintHour(hours, at.day, at.hour, isOn));
  };
  const end = () => {
    painting.current = undefined;
  };
  const setDay = (day: number) => {
    const isOn = HOURS.some((hour) => !isHourOn(hours, day, hour));
    onChange(hours.map((mask, index) => (index === day ? (isOn ? (1 << 24) - 1 : 0) : mask)));
  };
  const setHour = (hour: number) => {
    const isOn = DAY_NAMES.some((_, day) => !isHourOn(hours, day, hour));
    onChange(hours.map((mask) => (isOn ? mask | (1 << hour) : mask & ~(1 << hour))));
  };
  return (
    <Box ref={scroller} className={pick(classes, 'scroller')}>
      <Box
        className={pick(classes, 'grid')}
        role="group"
        aria-label="Days and hours it shows"
        onPointerDown={(event) => {
          const at = cellOf(event.target);
          dragPainted.current = false;
          if (!at || event.pointerType === 'touch') return;
          dragPainted.current = true;
          painting.current = !isHourOn(hours, at.day, at.hour);
          apply(at);
        }}
        onPointerMove={(event) => {
          // A finger's moves all go to the square it went down on, so the square under it is looked up.
          if (painting.current !== undefined)
            apply(cellOf(document.elementFromPoint(event.clientX, event.clientY)));
        }}
        onPointerUp={end}
        onPointerCancel={end}
      >
        <Box ref={head} className={pick(classes, 'head')} />
        {DAY_NAMES.map((name, day) => (
          <Box
            key={name}
            component="button"
            type="button"
            className={`${pick(classes, 'edge')} ${pick(classes, 'head')}`}
            aria-label={`Every hour of ${name}`}
            onClick={() => {
              setDay(day);
            }}
          >
            <Text kind="strong" size="sm" ta="center">
              {name}
            </Text>
          </Box>
        ))}
        {HOURS.flatMap((hour) => [
          <Box
            key={`h${hour}`}
            component="button"
            type="button"
            className={`${pick(classes, 'edge')} ${pick(classes, 'hour')}`}
            aria-label={`${hourText(hour)} on every day`}
            onClick={() => {
              setHour(hour);
            }}
          >
            <Text size="xs" tone="quiet">
              {hourText(hour)}
            </Text>
          </Box>,
          ...DAY_NAMES.map((name, day) => {
            const isOn = isHourOn(hours, day, hour);
            return (
              <Box
                key={`${hour}-${name}`}
                component="button"
                type="button"
                className={pick(classes, 'cell')}
                data-day={day}
                data-hour={hour}
                data-on={isOn || undefined}
                aria-label={`${name} ${hourText(hour)}`}
                aria-pressed={isOn}
                onClick={() => {
                  // A finger turns a square over by tapping it; a drag already painted it.
                  if (dragPainted.current) dragPainted.current = false;
                  else onChange(paintHour(hours, day, hour, !isOn));
                }}
                onKeyDown={() => {
                  // A key press is not the end of a drag: let its click turn the square over.
                  dragPainted.current = false;
                }}
              />
            );
          }),
        ])}
      </Box>
    </Box>
  );
}
