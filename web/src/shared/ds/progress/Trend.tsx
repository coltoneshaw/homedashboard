import { AreaChart } from '@mantine/charts';
import { Box } from '@mantine/core';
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
}

interface TrendProperties {
  /**
  How far along it was at each step in time, oldest first.
  */
  points: readonly TrendPoint[];
  /**
  What the chart measures, for screen readers.
  */
  label: string;
  /**
  Where on-pace is today, 0 to 100. Drawn as a dashed line.
  */
  pace?: number;
  color?: string;
  /**
  Draw the axes, the grid and a tooltip, for a chart someone has opened to
  read. Without it the chart is a quick shape for a tile, with where it is
  now written on it.
  */
  isDetailed?: boolean;
}

const INK = 'var(--mantine-color-text)';
const tick = { fontSize: 'var(--mantine-font-size-sm)', fill: 'currentColor' };

/**
A chart of how a goal has moved over time. It charts percentages only, so it
is safe for money on the wall.
*/
export function Trend({ points, label, pace, color = INK, isDetailed = false }: TrendProperties) {
  const last = points.at(-1)?.value ?? 0;
  const highest = Math.max(pace ?? 0, ...points.map((point) => point.value));
  // An opened chart is read against the whole way there; a tile shows the shape of the climb.
  const top = isDetailed ? Math.max(100, highest) : Math.max(10, Math.ceil(highest * 1.15));
  return (
    <Box
      className={pick(classes, 'trend')}
      mod={{ detailed: isDetailed }}
      role="img"
      aria-label={`${label}: now ${last} percent`}
    >
      {isDetailed ? null : (
        <Text className={pick(classes, 'now')} aria-hidden>
          {`${last}%`}
        </Text>
      )}
      <AreaChart
        className={pick(classes, 'chart')}
        h="auto"
        data={[...points]}
        dataKey="label"
        series={[{ name: 'value', label: 'How far', color: color }]}
        curveType="monotone"
        unit="%"
        strokeWidth={3}
        fillOpacity={0.16}
        withGradient={false}
        withDots={isDetailed}
        withXAxis={isDetailed}
        withYAxis={isDetailed}
        withTooltip={isDetailed}
        gridAxis={isDetailed ? 'y' : 'none'}
        tickLine="none"
        textColor={INK}
        xAxisProps={{ tick, interval: 'preserveStartEnd', tickMargin: 10 }}
        yAxisProps={{
          tick,
          domain: [0, top],
          width: 72,
          ...(isDetailed && { ticks: [0, 25, 50, 75, 100] }),
        }}
        areaChartProps={{ margin: { top: 12, right: 12, bottom: 0, left: 0 } }}
        {...(pace === undefined
          ? {}
          : {
              referenceLines: [
                {
                  y: pace,
                  color: INK,
                  strokeDasharray: '6 6',
                  ...(isDetailed && { label: 'On pace today', labelPosition: 'insideBottomLeft' }),
                },
              ],
            })}
      />
    </Box>
  );
}
