import type { ReactNode } from 'react';
import { cx } from '@/shared/wall/cx';
import classes from './TopDecoration.module.css';
import { useTheme } from './useTheme';

const STROKE = { stroke: '#1d1d27', strokeWidth: 2 };

function pick<T>(values: readonly T[], index: number, fallback: T): T {
  return values[index % values.length] ?? fallback;
}

/**
A wire with 32 bulbs at 80 px pitch.
*/
function lights(fills: readonly string[]): ReactNode {
  const dips = Array.from({ length: 32 }, (_, index) => {
    return ` Q ${index * 80 + 40} 34 ${(index + 1) * 80} 10`;
  });
  return (
    <>
      <path d={`M0 10${dips.join('')}`} fill="none" {...STROKE} />
      {dips.map((_, index) => (
        <ellipse
          key={index}
          cx={index * 80 + 40}
          cy={27}
          rx={7}
          ry={10}
          fill={pick(fills, index, '#ffffff')}
          {...STROKE}
        />
      ))}
    </>
  );
}

/**
20 hearts at 128 px pitch, in two alternating sizes.
*/
function hearts(fills: readonly string[]): ReactNode {
  return Array.from({ length: 20 }, (_, index) => (
    <path
      key={index}
      transform={`translate(${index * 128 + 64} ${index % 2 === 0 ? 8 : 14}) scale(${index % 2 === 0 ? 1.2 : 0.9})`}
      d="M0 6 C-10 -6 -22 4 0 20 C22 4 10 -6 0 6Z"
      fill={pick(fills, index, '#ffffff')}
      {...STROKE}
    />
  ));
}

const EGG_TILTS = [-12, 10, 0];

/**
20 eggs at 128 px pitch, tilted -12, 10 and 0 degrees in turn.
*/
function eggs(fills: readonly string[]): ReactNode {
  return Array.from({ length: 20 }, (_, index) => {
    const cx = index * 128 + 64;
    return (
      <ellipse
        key={index}
        cx={cx}
        cy={22}
        rx={11}
        ry={15}
        transform={`rotate(${pick(EGG_TILTS, index, 0)} ${cx} 22)`}
        fill={pick(fills, index, '#ffffff')}
        {...STROKE}
      />
    );
  });
}

/**
A line with 32 bunting triangles at 80 px pitch.
*/
function bunting(fills: readonly string[]): ReactNode {
  return (
    <>
      <path d="M0 6 H2560" fill="none" {...STROKE} />
      {Array.from({ length: 32 }, (_, index) => (
        <path
          key={index}
          d={`M${index * 80 + 10} 6 L${index * 80 + 70} 6 L${index * 80 + 40} 38 Z`}
          fill={pick(fills, index, '#ffffff')}
          {...STROKE}
        />
      ))}
    </>
  );
}

const SHAPES = { lights, hearts, eggs, bunting };

interface TopDecorationProperties {
  /**
  The people's colours in order, for a theme with no palette of its own.
  */
  peopleColors?: string[];
}

/**
The strip along the top of the wall that a theme hangs up: fairy lights,
hearts, eggs or bunting, 2560 by 44 on the canvas. Purely decorative. Draws
nothing for a theme without one.
*/
export function TopDecoration({ peopleColors = [] }: TopDecorationProperties) {
  const { theme } = useTheme();
  if (theme.decoration === 'none') return null;
  const fills =
    theme.decorationPalette.length > 0 ? theme.decorationPalette : [...peopleColors, theme.accent];
  return (
    <svg
      aria-hidden="true"
      data-decoration={theme.decoration}
      className={cx(classes, 'root')}
      viewBox="0 0 2560 44"
      preserveAspectRatio="xMidYMin slice"
    >
      {SHAPES[theme.decoration](fills)}
    </svg>
  );
}
