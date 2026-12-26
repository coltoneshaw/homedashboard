import { Box, getThemeColor, Progress, useMantineTheme } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './PaceBar.module.css';

/**
A mark on a `band` bar, at a value on its scale: today, a limit. `plain` is
drawn in the color of the words around it.
*/
export interface PaceMark {
  at: number;
  tone?: 'plain' | 'active' | 'attention';
}

interface PaceBarProperties {
  /**
  How far along, 0 to `scale`.
  */
  value: number;
  /**
  Where on-pace is today, 0 to 100. Leave out for a plain bar.
  */
  pace?: number;
  /**
  What the bar measures, for screen readers.
  */
  label: string;
  color?: string;
  size?: 'sm' | 'md' | 'lg';
  /**
  `thin` is the default, capped at `barMaxPx`. `thick` is `barThickPx` with a
  `todayMarkThickPx` today mark, for a screen where the bar is the picture.
  `band` is the Money bar: 16 tall with marks 24 tall, on a tint of its own
  fill; it takes `marks`, `scale` and `track`.
  */
  weight?: 'thin' | 'thick' | 'band';
  /**
  `band` only: marks on the bar, each at a value on the scale.
  */
  marks?: readonly PaceMark[];
  /**
  `band` only: what a full bar stands for, 100 unless set. A value past it
  draws a full bar; a limit at 100 on a scale of 120 sits short of the end.
  */
  scale?: number;
  /**
  `band` only: the track under the fill, a tint of the fill (the default) or
  of the theme's active color.
  */
  track?: 'fill' | 'active';
}

/**
A bar toward a total, with a tick where you would be if you were on pace.
Used for "reach a number" and "stay under" goals. It never shows an amount.
*/
export function PaceBar({
  value,
  pace,
  label,
  color,
  size = 'md',
  weight = 'thin',
  marks = [],
  scale = 100,
  track = 'fill',
}: PaceBarProperties) {
  const theme = useMantineTheme();
  if (weight === 'band') {
    // A theme key ("coral") reads as the theme's color, as Progress reads it on the other weights.
    const fill = color
      ? getThemeColor(color, theme)
      : 'var(--wall-active, var(--mantine-primary-color-filled))';
    return (
      <Box
        className={pick(classes, 'band')}
        role="img"
        aria-label={label}
        data-weight="band"
        data-track={track}
        __vars={{ '--band-fill': fill }}
      >
        <Box
          className={pick(classes, 'fill')}
          __vars={{ '--band-width': `${(Math.min(value, scale) / scale) * 100}%` }}
        />
        {marks.map((mark) => (
          <Box
            key={mark.at}
            className={pick(classes, 'mark')}
            data-tone={mark.tone ?? 'plain'}
            __vars={{ '--mark-left': `${(mark.at / scale) * 100}%` }}
          />
        ))}
      </Box>
    );
  }
  return (
    <Box className={pick(classes, 'root')} data-weight={weight}>
      <Progress
        value={value}
        size={weight === 'thick' ? 'thick' : size}
        {...(weight === 'thick' ? { radius: 'xl' } : {})}
        aria-label={label}
        {...(color ? { color } : {})}
      />
      {pace === undefined ? null : (
        <Box
          className={pick(classes, 'pace')}
          role="img"
          aria-label={`On pace would be ${pace} percent`}
          __vars={{ '--pace-left': `${pace}%` }}
        />
      )}
    </Box>
  );
}
