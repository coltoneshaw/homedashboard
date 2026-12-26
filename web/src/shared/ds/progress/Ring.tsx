import { DonutChart } from '@mantine/charts';
import { Box } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { clampPercent } from '@/lib/math';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Ring.module.css';

interface RingProperties {
  /**
  How far along, 0 to 100.
  */
  value: number;
  /**
  What the ring measures, for screen readers.
  */
  label: string;
  /**
  The color of the filled part. Defaults to the theme's mark color. The
  part still to go is a tint of the same color.
  */
  color?: string;
  /**
  Words for the middle instead of the percent: what is drawn, and what a
  screen reader hears ("3 of 5" and "3 of 5 done"). The fill still follows value.
  */
  center?: { text: string; spoken: string };
}

/**
The size before the box has been measured, and where nothing measures (tests).
*/
const UNMEASURED = 96;

/**
A ring that fills as a goal gets closer, with the percentage in the middle, or words a caller gives.
Good for a goal shown small, and for money: it says how far, never how much.
*/
export function Ring({
  value,
  label,
  color = 'var(--wall-mark, var(--mantine-color-text))',
  center,
}: RingProperties) {
  const shown = clampPercent(value);
  const { ref, width, height } = useElementSize();
  const across = Math.floor(Math.min(width, height)) || UNMEASURED;
  const words = center?.text ?? `${shown}%`;
  // A percent keeps its size; longer words shrink to stay inside the hole, on one line.
  const letters = Math.max(words.length, 1);
  const fontSize = across * Math.min(0.24, 1.1 / letters);
  return (
    <Box
      ref={ref}
      className={pick(classes, 'ring')}
      role="img"
      aria-label={`${label}: ${center?.spoken ?? `${shown} percent`}`}
    >
      <Box className={pick(classes, 'chart')}>
        <DonutChart
          size={across}
          // Mantine sizes the box in rem, which the wall scales up; the ring itself is in pixels.
          style={{ width: across, height: across, minWidth: across, minHeight: across }}
          thickness={Math.max(6, Math.round(across * 0.13))}
          data={[
            { name: 'Done', value: shown, color: color },
            {
              name: 'To go',
              value: 100 - shown,
              color: `color-mix(in srgb, ${color} 18%, transparent)`,
            },
          ]}
          startAngle={90}
          endAngle={-270}
          strokeWidth={0}
          withTooltip={false}
          pieProps={{ isAnimationActive: false }}
        />
        <Text
          className={pick(classes, 'text')}
          style={{ fontSize, whiteSpace: 'nowrap' }}
          aria-hidden
        >
          {words}
        </Text>
      </Box>
    </Box>
  );
}
