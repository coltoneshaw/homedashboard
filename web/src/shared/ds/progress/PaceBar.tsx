import { Box, Progress } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './PaceBar.module.css';

interface PaceBarProperties {
  /**
  How far along, 0 to 100.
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
}

/**
A bar toward a total, with a tick where you would be if you were on pace.
Used for "reach a number" and "stay under" goals. It never shows an amount.
*/
export function PaceBar({ value, pace, label, color, size = 'md' }: PaceBarProperties) {
  return (
    <Box className={pick(classes, 'root')}>
      <Progress
        value={value}
        size={size}
        aria-label={label}
        classNames={{ root: pick(classes, 'bar') }}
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
