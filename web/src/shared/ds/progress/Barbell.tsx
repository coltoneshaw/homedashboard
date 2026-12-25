import { Box } from '@mantine/core';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Barbell.module.css';

interface BarbellProperties {
  /**
  The plates on one side, heaviest first, in the unit given: [45, 10, 5, 2.5].
  The other side is the same, mirrored. Empty draws the bare bar.
  */
  plates: readonly number[];
  /**
  What the bar alone weighs, in the same unit: 45.
  */
  bar: number;
  /**
  The unit said after the weights: "lb" or "kg".
  */
  unit: string;
  /**
  The plate drawn at full height: 45 for pounds, 20 for kilograms. A plate is
  drawn as tall as its share of it, and never shorter than a quarter.
  */
  tallest: number;
}

const SHORTEST = 0.25;

function said(plates: readonly number[]): string {
  return plates.length < 2
    ? plates.map(String).join('')
    : `${plates.slice(0, -1).join(', ')} and ${String(plates.at(-1))}`;
}

/**
A loaded barbell: the plates on each side as thin discs seen edge on, the
heaviest by the collar, the same on both sides, and one line of what is on it.
The weights are worked out by the caller (the server); this only draws them.
With numbers hidden the line under the bar goes and the drawing stays.
*/
export function Barbell({ plates, bar, unit, tallest }: BarbellProperties) {
  const isHidden = useIsNumbersHidden();
  const heightOf = (plate: number) =>
    `${String(Math.max(SHORTEST, Math.min(1, plate / tallest)) * 100)}%`;
  const side = (order: readonly number[], name: string) => (
    <Box className={pick(classes, 'side')}>
      {order.map((plate, place) => (
        <Box
          key={`${name}${String(place)}`}
          className={pick(classes, 'plate')}
          style={{ '--plate-height': heightOf(plate) }}
        />
      ))}
    </Box>
  );
  const words =
    plates.length === 0
      ? `The bar alone, ${String(bar)} ${unit}`
      : `${plates.join(' · ')} each side · bar ${String(bar)}`;
  const spoken =
    plates.length === 0
      ? `The bar alone, ${String(bar)} ${unit}`
      : `Each side ${said(plates)} ${unit} on a ${String(bar)} ${unit} bar`;
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={isHidden ? 'A loaded bar' : spoken}
    >
      <Box className={pick(classes, 'bar')} aria-hidden>
        <Box className={pick(classes, 'sleeve')} />
        {side(plates.toReversed(), 'l')}
        <Box className={pick(classes, 'collar')} />
        <Box className={pick(classes, 'shaft')} />
        <Box className={pick(classes, 'collar')} />
        {side(plates, 'r')}
        <Box className={pick(classes, 'sleeve')} />
      </Box>
      {isHidden ? null : (
        <Text className={pick(classes, 'words')} size="xs" kind="strong" aria-hidden>
          {words}
        </Text>
      )}
    </Box>
  );
}
