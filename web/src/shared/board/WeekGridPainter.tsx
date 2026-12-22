import { Box } from '@mantine/core';
import { useRef } from 'react';
import { pick, Text } from '@/shared/ds';
import { DAY_NAMES, isHourOn, paintHour } from './schedule';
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
    <Box className={pick(classes, 'scroller')}>
      <Box
        className={pick(classes, 'grid')}
        role="group"
        aria-label="Days and hours it shows"
        onPointerDown={(event) => {
          const at = cellOf(event.target);
          if (!at) return;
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
        <Box className={pick(classes, 'head')} />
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
            aria-label={`${hour}:00 on every day`}
            onClick={() => {
              setHour(hour);
            }}
          >
            <Text size="xs" tone="quiet">{`${hour}:00`}</Text>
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
                aria-label={`${name} ${hour}:00`}
                aria-pressed={isOn}
                onKeyDown={(event) => {
                  // A pointer paints on going down; the keyboard turns a square over.
                  if (event.key !== 'Enter' && event.key !== ' ') return;
                  event.preventDefault();
                  onChange(paintHour(hours, day, hour, !isOn));
                }}
              />
            );
          }),
        ])}
      </Box>
    </Box>
  );
}
