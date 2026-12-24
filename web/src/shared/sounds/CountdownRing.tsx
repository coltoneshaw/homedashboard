import { Box } from '@mantine/core';
import { clamp } from '@/lib/math';
import { fitToScreen, soundSize, Text } from '@/shared/ds';

const display = 'var(--mantine-font-family-headings)';

interface CountdownRingProperties {
  /**
  What is left, written: "7:42".
  */
  left: string;
  /**
  How much of the ring is still filled, 0 to 1.
  */
  share: number;
  /**
  What it counts down to, for screen readers.
  */
  label: string;
  /**
  Size on the wall in pixels; it shrinks with the screen.
  */
  size?: number;
}

/**
A countdown drawn as a ring that empties, with the time inside. It shrinks
with the screen, to half its size on a phone.
*/
export function CountdownRing({
  left,
  share,
  label,
  size = soundSize.ring,
}: CountdownRingProperties) {
  const r = 80;
  const c = 2 * Math.PI * r;
  const kept = clamp(share, 0, 1);
  return (
    <Box
      style={{
        position: 'relative',
        width: fitToScreen(size, 0.5),
        aspectRatio: '1',
        flex: 'none',
      }}
    >
      <svg
        viewBox="0 0 200 200"
        width="100%"
        height="100%"
        style={{ display: 'block' }}
        role="img"
        aria-label={`${label}, ${left} left`}
      >
        <circle
          cx="100"
          cy="100"
          r={r}
          fill="none"
          stroke="currentColor"
          strokeOpacity="0.15"
          strokeWidth="16"
        />
        <circle
          cx="100"
          cy="100"
          r={r}
          fill="none"
          stroke="currentColor"
          strokeWidth="16"
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={c * (1 - kept)}
          transform="rotate(-90 100 100)"
        />
      </svg>
      <Box style={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center' }}>
        <Text
          kind="strong"
          style={{ fontFamily: display, fontSize: fitToScreen(size * 0.24, 0.5), lineHeight: 1 }}
        >
          {left}
        </Text>
      </Box>
    </Box>
  );
}
