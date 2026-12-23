import { Box, Stack } from '@mantine/core';
import { IconTriangleInvertedFilled } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Button } from '../base/Button';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './SpinWheel.module.css';

interface SpinWheelProperties {
  /**
  What is on the wheel, clockwise from the top. Six to ten read well.
  */
  prizes: readonly string[];
  /**
  How far the wheel has turned, in degrees. Raise it to spin: the wheel
  eases round to the new angle. The server picks the prize and the angle.
  */
  turn: number;
  /**
  Leave out to show the wheel without a spin button.
  */
  onSpin?: () => void;
  isSpinning?: boolean;
  /**
  Called when the wheel comes to rest after a turn.
  */
  onLanded?: () => void;
}

const fills = ['sun', 'coral', 'chalk'] as const;

/**
Whether a label on a spoke at this angle (clockwise from the top, where the
wheel comes to rest) would read upside down. A label runs from the rim to the
center, so on the right half it is turned round to read left to right, or
bottom to top.
*/
function isUpsideDown(angle: number): boolean {
  const resting = ((angle % 360) + 360) % 360;
  return resting < 180;
}

/**
The reward wheel. The pointer at the top marks the prize.
*/
export function SpinWheel({
  prizes,
  turn,
  onSpin,
  isSpinning = false,
  onLanded,
}: SpinWheelProperties) {
  const slice = 360 / prizes.length;
  const stops = prizes
    .map((_, index) => {
      const fill = fills[index % fills.length] ?? 'sun';
      return `var(--mantine-color-${fill}-filled) ${index * slice}deg ${(index + 1) * slice}deg`;
    })
    .join(', ');
  return (
    <Stack gap="md" align="center">
      <Box className={pick(classes, 'frame')}>
        <Icon of={IconTriangleInvertedFilled} className={pick(classes, 'pointer')} />
        <Box
          className={pick(classes, 'wheel')}
          role="img"
          aria-label={`Reward wheel: ${prizes.join(', ')}`}
          __vars={{ '--wheel-stops': stops, '--wheel-turn': `${turn}deg` }}
          onTransitionEnd={(event) => {
            if (event.target === event.currentTarget) onLanded?.();
          }}
        >
          {prizes.map((prize, index) => {
            const angle = (index + 0.5) * slice;
            return (
              <Box
                key={prize}
                className={pick(classes, 'spoke')}
                __vars={{ '--spoke-angle': `${angle}deg` }}
              >
                <Text
                  className={pick(classes, 'prize')}
                  size="sm"
                  kind="strong"
                  data-flipped={isUpsideDown(angle + turn) || undefined}
                >
                  {prize}
                </Text>
              </Box>
            );
          })}
        </Box>
      </Box>
      {onSpin ? (
        <Button size="lg" onClick={onSpin} disabled={isSpinning}>
          Spin the wheel
        </Button>
      ) : null}
    </Stack>
  );
}
