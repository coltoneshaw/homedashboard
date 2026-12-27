import { AreaChart } from '@mantine/charts';
import { Box } from '@mantine/core';
import { shortDay } from '@/lib/dates';
import { Figure } from '../base/Figure';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Trend.module.css';

/**
How far along a goal was at one point in time.
*/
export interface TrendPoint {
  /**
  When, in a word or two: "Mar", "Week 4".
  */
  label: string;
  /**
  How far along, 0 to 100.
  */
  value: number;
  /**
  A point that marks something, such as a month's end: drawn as a dot.
  */
  isMarked?: boolean;
}

/**
A real value on one day, in whatever unit the caller scales it to.
*/
export interface TrendValue {
  /**
  The day, as `YYYY-MM-DD`.
  */
  on: string;
  /**
  The value on that day, already scaled for display.
  */
  value: number;
  /**
  A point that marks something, such as a month's end: drawn as a dot.
  */
  isMarked?: boolean;
}

interface TrendShared {
  /**
  What the chart measures, for screen readers.
  */
  label: string;
  color?: string;
  /**
  Draw the axes, the grid and a tooltip, for a chart someone has opened to
  read. Without it the chart is a quick shape for a tile, with where it is
  now written on it.
  */
  isDetailed?: boolean;
}

interface TrendInPercent extends TrendShared {
  /**
  How far along it was at each step in time, oldest first.
  */
  points: readonly TrendPoint[];
  /**
  Where on-pace is today, 0 to 100. Drawn as a dashed line.
  */
  pace?: number;
  values?: never;
  due?: never;
  format?: never;
}

interface TrendInValues extends TrendShared {
  /**
  The real values, oldest first, one per day.
  */
  values: readonly TrendValue[];
  /**
  What had come due by each day, drawn as a stepped line beside `values`.
  */
  due?: readonly TrendValue[];
  /**
  Writes a value for the axis, the tooltip and the read-out: "$12" or "4 books".
  */
  format: (value: number) => string;
  points?: never;
  pace?: never;
}

type TrendProperties = TrendInPercent | TrendInValues;

const INK = 'var(--mantine-color-text)';
const tick = { fontSize: 'var(--mantine-font-size-sm)', fill: 'currentColor' };
/**
What an axis label is when numbers are hidden: a mark, never a figure.
*/
const HIDDEN_TICK = '\u{25AA}\u{25AA}\u{25AA}';

interface Row {
  on: string;
  value: number | undefined;
  due: number | undefined;
  isMarked: boolean;
}

/**
The one weight of every line in a trend; a second line is told apart by its dashes.
*/
const LINE = 2;
const DOT = 5;

/**
A dot on a marked point only. Recharts asks for every point; an unmarked one draws nothing.
*/
function markDot({
  cx,
  cy,
  stroke,
  payload,
  index,
}: {
  cx?: number | undefined;
  cy?: number | undefined;
  stroke?: string | undefined;
  payload?: { isMarked?: boolean | undefined } | undefined;
  index?: number | undefined;
}) {
  const isDrawn = cx !== undefined && cy !== undefined && payload?.isMarked === true;
  return isDrawn ? (
    <circle key={index} cx={cx} cy={cy} r={DOT} fill={stroke} stroke="none" />
  ) : (
    <g key={index} />
  );
}

function rowsOf(values: readonly TrendValue[], due: readonly TrendValue[] = []): Row[] {
  const days = [...new Set([...values, ...due].map((point) => point.on))].toSorted((a, b) =>
    a.localeCompare(b),
  );
  return days.map((on) => ({
    on,
    value: values.find((point) => point.on === on)?.value,
    due: due.find((point) => point.on === on)?.value,
    isMarked: values.some((point) => point.on === on && point.isMarked === true),
  }));
}

/**
A chart of how something has moved over time. With `points` it charts
percentages only, so it is safe for money on the wall. With `values` it
charts real values in the caller's own unit, and an optional `due` line shows
what had come due; with numbers hidden it keeps its shape and loses every
figure.
*/
export function Trend(properties: TrendProperties) {
  const isHidden = useIsNumbersHidden();
  const { label, color = INK, isDetailed = false } = properties;
  const isReal = properties.values !== undefined;
  const real = isReal ? realChart(properties, isHidden) : undefined;
  const percent = isReal ? undefined : percentChart(properties);
  const now = real?.now ?? percent?.now ?? '';
  return (
    <Box
      className={pick(classes, 'trend')}
      mod={{ detailed: isDetailed }}
      role="img"
      aria-label={real?.name ?? percent?.name ?? label}
    >
      {isDetailed ? null : (
        <Text className={pick(classes, 'now')} aria-hidden>
          {real ? <Figure value={now} /> : now}
        </Text>
      )}
      <AreaChart
        className={pick(classes, 'chart')}
        h="auto"
        data={real?.rows ?? percent?.rows ?? []}
        dataKey={real ? 'on' : 'label'}
        series={real?.series(color) ?? [{ name: 'value', label: 'How far', color }]}
        curveType="monotone"
        strokeWidth={LINE}
        fillOpacity={0.5}
        withGradient
        withDots
        withXAxis={isDetailed}
        withYAxis={isDetailed}
        withTooltip={isDetailed && !isHidden}
        gridAxis={isDetailed ? 'y' : 'none'}
        tickLine="none"
        textColor={INK}
        xAxisProps={{
          tick,
          interval: 'preserveStartEnd',
          tickMargin: 10,
          ...(real && { tickFormatter: (on: string) => shortDay(on) }),
        }}
        yAxisProps={{
          tick,
          domain: [0, real?.top ?? percent?.top(isDetailed) ?? 10],
          width: 72,
          ...(isDetailed && percent && { ticks: [0, 25, 50, 75, 100] }),
          ...(real && { tickFormatter: real.tick }),
        }}
        areaChartProps={{ margin: { top: DOT, right: 0, bottom: 0, left: 0 } }}
        {...(real
          ? {
              valueFormatter: real.format,
              connectNulls: true,
              areaProps: (item: { name: string }) =>
                item.name === 'due'
                  ? { type: 'stepAfter', fill: 'none', strokeDasharray: '6 6', dot: false }
                  : { dot: markDot },
            }
          : { unit: '%', areaProps: { dot: markDot } })}
        {...(percent?.pace === undefined
          ? {}
          : {
              referenceLines: [
                {
                  y: percent.pace,
                  color: INK,
                  strokeDasharray: '6 6',
                  strokeWidth: LINE,
                  ...(isDetailed && { label: 'On pace today', labelPosition: 'insideBottomLeft' }),
                },
              ],
            })}
      />
    </Box>
  );
}

function percentChart({ points, label, pace }: TrendInPercent) {
  const last = points.at(-1)?.value ?? 0;
  const highest = Math.max(pace ?? 0, ...points.map((point) => point.value));
  return {
    rows: [...points],
    pace,
    now: `${String(last)}%`,
    name: `${label}: now ${String(last)} percent`,
    // An opened chart is read against the whole way there; a tile shows the shape of the climb.
    top: (isDetailed: boolean) =>
      isDetailed ? Math.max(100, highest) : Math.max(10, Math.ceil(highest * 1.15)),
  };
}

function realChart({ values, due = [], label, format }: TrendInValues, isHidden: boolean) {
  const last = values.at(-1)?.value;
  const lastDue = due.at(-1)?.value;
  const highest = Math.max(
    1,
    ...values.map((point) => point.value),
    ...due.map((point) => point.value),
  );
  const said = [
    last === undefined ? undefined : `now ${format(last)}`,
    lastDue === undefined ? undefined : `${format(lastDue)} had come due`,
  ].filter((part) => part !== undefined);
  return {
    rows: rowsOf(values, due),
    now: last === undefined ? '' : format(last),
    // Hidden, the read-out is the label alone: no figure, not even in the description.
    name: isHidden || said.length === 0 ? label : `${label}: ${said.join(', ')}`,
    series: (color: string) => [
      { name: 'value', label: 'So far', color },
      ...(due.length > 0 ? [{ name: 'due', label: 'Had come due', color: INK }] : []),
    ],
    top: Math.ceil(highest * 1.15),
    tick: (value: number) => (isHidden ? HIDDEN_TICK : format(value)),
    format: (value: number) => (isHidden ? HIDDEN_TICK : format(value)),
  };
}
