import { Box } from '@mantine/core';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { pick } from '../internal/pick';
import classes from './ValueBars.module.css';
import { barHeights, drawnValues } from './valueBarHeights';

interface ValueBarsProperties {
  /**
  The values, oldest first, each zero or more. The last one is drawn as the one
  that matters now. One that is not a finite number is left out.
  */
  values: readonly number[];
  /**
  What the bars are, for screen readers: "Squat, last five".
  */
  label: string;
  /**
  The unit said after the values: "pounds".
  */
  unit: string;
  /**
  Writes one value for screen readers: "242.5". Left out, the number as it is.
  */
  format?: (value: number) => string;
}

/**
A short history as bars, oldest first, the latest in the active color: a
lift's weight over its last sessions. Nothing is drawn for no values.
*/
export function ValueBars({ values: given, label, unit, format = String }: ValueBarsProperties) {
  const isHidden = useIsNumbersHidden();
  const values = drawnValues(given);
  if (values.length === 0) return null;
  const heights = barHeights(values);
  const said = isHidden
    ? label
    : `${label}: ${values.map((value) => format(value)).join(', ')} ${unit}`;
  return (
    <Box className={pick(classes, 'root')} role="img" aria-label={said}>
      {heights.map((height, index) => (
        <Box
          // Bars have no identity but their position.
          key={index}
          className={pick(classes, 'bar')}
          data-now={index === heights.length - 1 || undefined}
          data-zero={height === 0 || undefined}
          __vars={{ '--bar-height': `${String(height)}%` }}
        />
      ))}
    </Box>
  );
}
