import { Box } from '@mantine/core';
import { daysBetween, monthName } from '@/lib/dates';
import { pick, Text } from '@/shared/ds';
import type { Running } from './historyFacts';
import classes from './oneGoal.module.css';

interface HistoryLineProperties {
  points: readonly Running[];
  /**
  Draw the months under the line and name the due line.
  */
  isLabelled?: boolean;
}

/**
A year as a line: what was done, and what had come due as a stepped dashed line.
*/
export function HistoryLine({ points, isLabelled = false }: HistoryLineProperties) {
  const first = points[0];
  const end = points.at(-1);
  if (!first || !end) return null;
  const start = `${first.on.slice(0, 7)}-01`;
  const span = Math.max(1, daysBetween(start, end.on));
  const top = Math.max(1, ...points.flatMap((point) => [point.doneMilli, point.dueMilli ?? 0]));
  const x = (on: string) => (daysBetween(start, on) / span) * 100;
  const y = (milli: number) => 100 - (milli / top) * 100;
  const done = [
    `${x(start)},100`,
    ...points.map((point) => `${x(point.on)},${y(point.doneMilli)}`),
  ];
  const stepped = points
    .filter((point) => point.dueMilli !== undefined)
    .map((point, index) => {
      const step = `H${x(point.on)} V${y(point.dueMilli ?? 0)}`;
      return index === 0 ? `M0,100 ${step}` : step;
    });
  const months = [...new Set(points.map((point) => point.on.slice(0, 7)))]
    .map((month) => `${month}-01`)
    .filter((_, index, all) => all.length <= 4 || index % 2 === 0);
  const due = stepped.join(' ');
  return (
    <>
      <Box className={pick(classes, 'chart')}>
        <svg viewBox="0 0 100 100" preserveAspectRatio="none" role="img" aria-label="Over the year">
          {due ? (
            <path
              d={`${due} H100`}
              fill="none"
              stroke="var(--mantine-color-text)"
              strokeWidth={2}
              strokeDasharray="4 4"
              vectorEffect="non-scaling-stroke"
            />
          ) : null}
          <polyline
            points={done.join(' ')}
            fill="none"
            stroke="var(--wall-active, var(--mantine-primary-color-filled))"
            strokeWidth={3}
            strokeLinejoin="round"
            vectorEffect="non-scaling-stroke"
          />
        </svg>
        {isLabelled && end.dueMilli !== undefined ? (
          <Text
            size="sm"
            style={{
              position: 'absolute',
              right: 0,
              top: `${String(Math.max(0, y(end.dueMilli) - 14))}%`,
            }}
          >
            Due
          </Text>
        ) : null}
      </Box>
      {isLabelled ? (
        <Box className={pick(classes, 'axis')} aria-hidden>
          {months.map((month) => (
            <Text
              key={month}
              size="sm"
              style={{ position: 'absolute', left: `${String(x(month))}%` }}
            >
              {monthName(month).slice(0, 3)}
            </Text>
          ))}
        </Box>
      ) : null}
    </>
  );
}
