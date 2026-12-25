import { Box } from '@mantine/core';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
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
  /**
  A word under each bar, one for each value as given ("Jul", "Aug"); "" where
  nothing is said. A bar left out for its value takes its word with it.
  */
  labels?: readonly string[];
  /**
  What to write over the bars that matter, one for each value as given: "$750";
  undefined where a bar says nothing. They are numbers, so they go while numbers
  are hidden.
  */
  marks?: readonly (string | undefined)[];
}

/**
A short history as bars, oldest first, the latest in the active color: a
lift's weight over its last sessions. Nothing is drawn for no values.
*/
export function ValueBars({
  values: given,
  label,
  unit,
  format = String,
  labels,
  marks,
}: ValueBarsProperties) {
  const isHidden = useIsNumbersHidden();
  const values = drawnValues(given);
  if (values.length === 0) return null;
  const heights = barHeights(values);
  // The words and marks follow the bars that are drawn, by their place in what was given.
  const kept = given.map((_value, index) => index).filter((index) => Number.isFinite(given[index]));
  const words = kept.map((index) => labels?.[index] ?? '');
  const overs = kept.map((index) => (isHidden ? undefined : marks?.[index]));
  const hasLabels = words.some((word) => word !== '');
  const hasMarks = overs.some((mark) => mark !== undefined && mark !== '');
  // The chart speaks once, through its label: each value with its word when it has one.
  const spoken = values.map((value, index) => {
    const word = words[index];
    return word ? `${word} ${format(value)}` : format(value);
  });
  const said = isHidden ? label : `${label}: ${spoken.join(', ')} ${unit}`;
  return (
    <Box className={pick(classes, 'root')} role="img" aria-label={said}>
      {heights.map((height, index) => (
        // Bars have no identity but their position.
        <Box key={index} className={pick(classes, 'column')}>
          {hasMarks ? (
            <Text size="sm" kind="strong" className={pick(classes, 'mark')} aria-hidden>
              {overs[index] ?? ''}
            </Text>
          ) : null}
          <Box className={pick(classes, 'track')}>
            <Box
              className={pick(classes, 'bar')}
              data-now={index === heights.length - 1 || undefined}
              data-zero={height === 0 || undefined}
              __vars={{ '--bar-height': `${String(height)}%` }}
            />
          </Box>
          {hasLabels ? (
            <Text size="sm" tone="quiet" className={pick(classes, 'word')} aria-hidden>
              {words[index] ?? ''}
            </Text>
          ) : null}
        </Box>
      ))}
    </Box>
  );
}
