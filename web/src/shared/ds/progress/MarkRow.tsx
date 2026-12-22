import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './MarkRow.module.css';

interface Mark {
  /**
  What is written in the box: a weekday or month initial.
  */
  label: string;
  /**
  done: it happened. missed: it did not. now: today or this month. open: still to come.
  */
  state: 'done' | 'missed' | 'now' | 'open';
}

interface MarkRowProperties {
  marks: readonly Mark[];
  /**
  What the row counts, for screen readers: "Workouts this week".
  */
  label: string;
  /**
  The colour of a done box; the default is the primary colour.
  */
  color?: string;
  /**
  Small unlettered pills, filled or plain, for a row that must never read as a score.
  */
  pills?: boolean;
}

/**
A row of lettered boxes, one per day or month, for "keep a rhythm" and "stay
under" goals: filled when it happened, coral when it was missed.
*/
export function MarkRow({ marks, label, color, pills }: MarkRowProperties) {
  const done = marks.filter((mark) => mark.state === 'done').length;
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={`${label}: ${done} of ${marks.length}`}
      __vars={color ? { '--mark-fill': color } : {}}
    >
      {marks.map((mark, index) => (
        // Marks have no identity but their position.
        <Box
          key={index}
          className={pick(classes, 'mark')}
          data-state={mark.state}
          data-shape={pills ? 'pill' : undefined}
        >
          {mark.label}
        </Box>
      ))}
    </Box>
  );
}
