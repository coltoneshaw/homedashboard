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
  The color of the filled part. Defaults to the text color.
  */
  color?: string;
}

/**
The size before the box has been measured, and where nothing measures (tests).
*/
const UNMEASURED = 96;

/**
A ring that fills as a goal gets closer, with the percentage in the middle.
Good for a goal shown small, and for money: it says how far, never how much.
*/
export function Ring({ value, label, color = 'var(--mantine-color-text)' }: RingProperties) {
  const shown = clampPercent(value);
  const { ref, width, height } = useElementSize();
  const across = Math.floor(Math.min(width, height)) || UNMEASURED;
  return (
    <Box
      ref={ref}
      className={pick(classes, 'ring')}
      role="img"
      aria-label={`${label}: ${shown} percent`}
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
              color: 'color-mix(in srgb, var(--mantine-color-text) 14%, transparent)',
            },
          ]}
          startAngle={90}
          endAngle={-270}
          strokeWidth={0}
          withTooltip={false}
          pieProps={{ isAnimationActive: false }}
        />
        <Text className={pick(classes, 'text')} style={{ fontSize: across * 0.24 }} aria-hidden>
          {`${shown}%`}
        </Text>
      </Box>
    </Box>
  );
}
