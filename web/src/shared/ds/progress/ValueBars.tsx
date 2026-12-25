import { Box } from '@mantine/core';
import { useLayoutEffect, useRef, useState } from 'react';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { afterFonts } from '../layout/afterFonts';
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

interface Fit {
  signature: string;
  isMeasured: boolean;
  isWordsOff: boolean;
  isMarksOff: boolean;
}

/**
Whether the words under the bars, and the amounts over them, fit their
columns. Each kind is all drawn or all dropped, never some and never clipped:
every one is drawn first and measured (a drawn text wider than its column
overflows it), and a kind with one that does not fit goes whole. It is measured
again when the chart changes size or what it says changes.
*/
function useRoom(signature: string) {
  const reference = useRef<HTMLDivElement>(null);
  const [state, setFit] = useState<Fit>({
    signature,
    isMeasured: false,
    isWordsOff: false,
    isMarksOff: false,
  });
  const fit: Fit =
    state.signature === signature
      ? state
      : { signature, isMeasured: false, isWordsOff: false, isMarksOff: false };
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box) return undefined;
    let width = box.clientWidth;
    const observer = new ResizeObserver(() => {
      if (box.clientWidth === width) return;
      width = box.clientWidth;
      setFit({ signature, isMeasured: false, isWordsOff: false, isMarksOff: false });
    });
    observer.observe(box);
    // What was measured in the fallback font is measured again in the real one.
    const stop = afterFonts(() => {
      setFit({ signature, isMeasured: false, isWordsOff: false, isMarksOff: false });
    });
    return () => {
      observer.disconnect();
      stop();
    };
  }, [signature]);
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box || fit.isMeasured) return;
    const isCut = (kind: string) =>
      [...box.querySelectorAll<HTMLElement>(`[data-kind="${CSS.escape(kind)}"]`)].some(
        (each) => each.scrollWidth > each.clientWidth + 1,
      );
    setFit({
      signature,
      isMeasured: true,
      isWordsOff: isCut('word'),
      isMarksOff: isCut('mark'),
    });
  }, [fit.isMeasured, signature]);
  return { reference, isWordsOff: fit.isWordsOff, isMarksOff: fit.isMarksOff };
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
  // The words and marks follow the bars that are drawn, by their place in what was given.
  const kept = given.map((_value, index) => index).filter((index) => Number.isFinite(given[index]));
  const words = kept.map((index) => labels?.[index] ?? '');
  const overs = kept.map((index) => (isHidden ? undefined : marks?.[index]));
  const { reference, isWordsOff, isMarksOff } = useRoom(
    `${words.join('|')}#${overs.join('|')}#${String(values.length)}`,
  );
  if (values.length === 0) return null;
  const heights = barHeights(values);
  // A kind that does not fit goes whole; the spoken label below still says all of it.
  const hasLabels = !isWordsOff && words.some((word) => word !== '');
  const hasMarks = !isMarksOff && overs.some((mark) => mark !== undefined && mark !== '');
  // The chart speaks once, through its label: each value with its word when it has one.
  const spoken = values.map((value, index) => {
    const word = words[index];
    return word ? `${word} ${format(value)}` : format(value);
  });
  const said = isHidden ? label : `${label}: ${spoken.join(', ')} ${unit}`;
  return (
    <Box
      ref={reference}
      className={pick(classes, 'root')}
      role="img"
      aria-label={said}
      mod={{ lone: heights.length === 1 }}
    >
      {heights.map((height, index) => (
        // Bars have no identity but their position.
        <Box key={index} className={pick(classes, 'column')}>
          {hasMarks ? (
            <Text
              size="sm"
              kind="strong"
              className={pick(classes, 'mark')}
              data-kind="mark"
              aria-hidden
            >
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
            <Text
              size="sm"
              tone="quiet"
              className={pick(classes, 'word')}
              data-kind="word"
              aria-hidden
            >
              {words[index] ?? ''}
            </Text>
          ) : null}
        </Box>
      ))}
    </Box>
  );
}
