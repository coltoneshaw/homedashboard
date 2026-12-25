import { Box } from '@mantine/core';
import { shortDay } from '@/lib/dates';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './DotLine.module.css';

/**
One value on one day.
*/
export interface DotValue {
  /**
  The day, as `YYYY-MM-DD`.
  */
  on: string;
  /**
  The value, already in the unit `format` writes.
  */
  value: number;
}

interface DotLineProperties {
  /**
  The values, oldest first. Only the last eight are drawn.
  */
  values: readonly DotValue[];
  /**
  What comes next, drawn ahead of the last as a dashed ring.
  */
  next: number;
  /**
  Writes a value: "245 lb".
  */
  format: (value: number) => string;
  /**
  What the line measures, said first: "Squat".
  */
  label: string;
}

/**
The most dots drawn.
*/
const MOST = 8;

/**
Room kept above the highest and under the lowest, as a share of the span.
*/
const PAD = 0.15;

function sentence(
  label: string,
  shown: readonly DotValue[],
  next: string,
  format: (value: number) => string,
) {
  const first = shown[0];
  const last = shown.at(-1);
  if (!first || !last) return `${label}: next ${next}`;
  if (shown.length === 1) return `${label}: ${format(first.value)} once, next ${next}`;
  return `${label}: ${String(shown.length)} times, from ${format(first.value)} to ${format(last.value)}, next ${next}`;
}

/**
A line of the last few values as dots, the last two written on it, and the
next one dashed ahead as a ring. The first day sits under the line. With
numbers hidden the dots and the ring stay and the words go.
*/
export function DotLine({ values, next, format, label }: DotLineProperties) {
  const isHidden = useIsNumbersHidden();
  const shown = values.slice(-MOST);
  const all = [...shown.map((dot) => dot.value), next];
  const low = Math.min(...all);
  const span = Math.max(Math.max(...all) - low, 1);
  const top = (value: number) => 100 - (PAD + ((value - low) / span) * (1 - 2 * PAD)) * 100;
  const slots = shown.length + 1;
  const left = (place: number) => ((place + 0.5) / slots) * 100;
  const points = shown
    .map((dot, place) => `${String(left(place))},${String(top(dot.value))}`)
    .join(' ');
  const last = shown.at(-1);
  const first = shown[0];
  const at = (place: number, value: number) => ({
    left: `${String(left(place))}%`,
    top: `${String(top(value))}%`,
  });
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={
        isHidden ? `${label}: a line of dots` : sentence(label, shown, format(next), format)
      }
    >
      <Box className={pick(classes, 'plot')} aria-hidden>
        <svg className={pick(classes, 'lines')} viewBox="0 0 100 100" preserveAspectRatio="none">
          {shown.length > 1 ? <polyline className={pick(classes, 'line')} points={points} /> : null}
          {last ? (
            <line
              className={pick(classes, 'ahead')}
              x1={left(shown.length - 1)}
              y1={top(last.value)}
              x2={left(slots - 1)}
              y2={top(next)}
            />
          ) : null}
        </svg>
        {shown.map((dot, place) => (
          <Box
            key={`${dot.on}${String(place)}`}
            className={pick(classes, 'at')}
            style={at(place, dot.value)}
          >
            <Box className={pick(classes, 'dot')} />
            {!isHidden && place >= shown.length - 2 ? (
              <Text
                className={pick(classes, 'value')}
                span
                size="sm"
                kind={place === shown.length - 1 ? 'strong' : 'body'}
                mod={{ under: place === shown.length - 1 && shown.length > 1 }}
              >
                {format(dot.value)}
              </Text>
            ) : null}
          </Box>
        ))}
        <Box className={pick(classes, 'at')} style={at(slots - 1, next)}>
          <Box className={pick(classes, 'ring')} />
          {isHidden ? null : (
            <Text
              className={pick(classes, 'value')}
              span
              size="sm"
              kind="strong"
              mod={{ end: true }}
            >
              {format(next)}
            </Text>
          )}
        </Box>
      </Box>
      {isHidden ? null : (
        <Box className={pick(classes, 'days')} aria-hidden>
          {first ? (
            <Text
              className={pick(classes, 'day')}
              span
              size="xs"
              tone="quiet"
              mod={{ start: true }}
              style={{ left: `${String(left(0))}%` }}
            >
              {shortDay(first.on)}
            </Text>
          ) : null}
          <Text
            className={pick(classes, 'day')}
            span
            size="xs"
            tone="quiet"
            mod={{ end: true }}
            style={{ left: `${String(left(slots - 1))}%` }}
          >
            Next
          </Text>
        </Box>
      )}
    </Box>
  );
}
