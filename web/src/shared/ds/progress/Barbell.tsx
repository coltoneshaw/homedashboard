import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { useElementSize } from '@mantine/hooks';
import { useIsNumbersHidden } from '../base/numbersHidden';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { barPaint, type PlatePaint, platePaint, unknownPlatePaint } from '../theme/tokens';
import classes from './Barbell.module.css';

interface BarbellProperties {
  /**
  The plates on one side, heaviest first, in the unit given: [45, 10, 5, 2.5].
  The other side is the same. Empty draws the bare bar.
  */
  plates: readonly number[];
  /**
  What the bar alone weighs, in the same unit: 45.
  */
  bar: number;
  /**
  The unit said after the weights: "lb" or "kg". It picks the plate colors.
  */
  unit: string;
  /**
  Grow to fill the space the parent gives it, as a tile does, instead of
  standing at its own height.
  */
  isFilling?: boolean;
  /**
  Drawn to the left of the drawing, above the line of plates: a tile's big
  number, so the drawing can stand as tall as the number and the line under it.
  */
  beside?: ReactNode;
}

// The drawing in its own units: the tallest plate is HEIGHT tall.
const HEIGHT = 300;
const SHAFT = 120;
const STOP = 10;
const GAP = 3;
const PLATE = 50;
const THIN = 46;
const SLEEVE = 110;
const NUMBER = 26;
const SLEEVE_NUMBER = 22;
// A plate's number is drawn only when it comes out at least this many pixels.
const LEGIBLE = 11;

function paintOf(unit: string, plate: number): PlatePaint {
  const table = unit === 'kg' ? platePaint.kg : platePaint.lb;
  return table[Math.round(plate * 100)] ?? unknownPlatePaint;
}

function said(plates: readonly number[]): string {
  return plates.length < 2
    ? plates.map(String).join('')
    : `${plates.slice(0, -1).join(', ')} and ${String(plates.at(-1))}`;
}

interface Placed {
  plate: number;
  paint: PlatePaint;
  x: number;
  width: number;
  height: number;
}

function place(plates: readonly number[], unit: string): { placed: Placed[]; sleeve: number } {
  let x = SHAFT + STOP + GAP;
  const placed = plates.map((plate) => {
    const paint = paintOf(unit, plate);
    const width = String(plate).length > 2 ? THIN : PLATE;
    const at = { plate, paint, x, width, height: paint.height * HEIGHT };
    x += width + GAP;
    return at;
  });
  return { placed, sleeve: x };
}

/**
One side of a loaded barbell, seen from the front: the shaft, the stop, the
plates heaviest first, each the same thin width, a little shorter as they get
lighter and painted by weight, and the sleeve end with the bar's weight. A
plate's weight is printed on it when it is big enough to read. One line under
it says what is on the bar. The weights are worked out by the caller (the
server); this only draws them. With numbers hidden every number goes and the
drawing stays.
*/
export function Barbell({ plates, bar, unit, isFilling = false, beside }: BarbellProperties) {
  const isHidden = useIsNumbersHidden();
  const { ref, width, height } = useElementSize();
  const { placed, sleeve } = place(plates, unit);
  const wide = sleeve + SLEEVE;
  const scale = width === 0 ? 1 : Math.min(height / HEIGHT, width / wide);
  const isLegible = !isHidden && NUMBER * scale >= LEGIBLE;
  const middle = HEIGHT / 2;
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
      data-filling={isFilling || undefined}
      data-beside={beside === undefined ? undefined : true}
    >
      {beside === undefined ? null : <Box className={pick(classes, 'lead')}>{beside}</Box>}
      <Box
        ref={ref}
        className={pick(classes, 'drawing')}
        role="img"
        aria-label={isHidden ? 'A loaded bar' : spoken}
        style={{ '--barbell-ratio': `${String(wide)} / ${String(HEIGHT)}` }}
      >
        <svg
          className={pick(classes, 'svg')}
          viewBox={`0 0 ${String(wide)} ${String(HEIGHT)}`}
          preserveAspectRatio="xMinYMid meet"
          aria-hidden
        >
          <rect x={0} y={middle - 8} width={SHAFT} height={16} rx={3} fill={barPaint.shaft} />
          <rect x={SHAFT} y={middle - 33} width={STOP} height={66} rx={3} fill={barPaint.stop} />
          {placed.map(({ plate, paint, x, width: across, height: tall }, index) => (
            <g key={`${String(index)}-${String(plate)}`} data-plate={plate}>
              <rect
                x={x}
                y={middle - tall / 2}
                width={across}
                height={tall}
                rx={7}
                fill={paint.face}
                className={paint.isPale ? pick(classes, 'edge') : undefined}
              />
              {isLegible ? (
                <text
                  x={x + across / 2}
                  y={middle}
                  className={pick(classes, 'number')}
                  fontSize={NUMBER}
                  fill={paint.number}
                  textAnchor="middle"
                  dominantBaseline="central"
                  transform={
                    String(plate).length > 2
                      ? `rotate(-90 ${String(x + across / 2)} ${String(middle)})`
                      : undefined
                  }
                >
                  {plate}
                </text>
              ) : null}
            </g>
          ))}
          <rect
            x={sleeve}
            y={middle - 22}
            width={SLEEVE}
            height={44}
            rx={6}
            fill={barPaint.sleeve}
            className={pick(classes, 'edge')}
          />
          {isLegible ? (
            <text
              x={sleeve + SLEEVE / 2}
              y={middle}
              className={pick(classes, 'number')}
              fontSize={SLEEVE_NUMBER}
              fill={barPaint.ink}
              textAnchor="middle"
              dominantBaseline="central"
            >
              {`${String(bar)} bar`}
            </text>
          ) : null}
        </svg>
      </Box>
      {isHidden ? null : (
        <Text className={pick(classes, 'words')} size="xs" kind="strong" aria-hidden>
          {words}
        </Text>
      )}
    </Box>
  );
}
