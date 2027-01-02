import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './MarkRow.module.css';

const MOST_LETTERED = 14;

interface Mark {
  /**
  What is written in the box: a weekday or month initial.
  */
  label: string;
  /**
  done: it happened. missed: it did not. caughtUp: it was missed and made up
  afterwards. skipped: it was set aside on purpose, so it is neither done nor
  missed. leftOut: it was cut short and does not count. now: today or this
  month. open: still to come.
  */
  state: 'done' | 'missed' | 'caughtUp' | 'skipped' | 'leftOut' | 'now' | 'open';
}

interface MarkRowProperties {
  marks: readonly Mark[];
  /**
  What the row counts, for screen readers: "Workouts this week".
  */
  label: string;
  /**
  The color of a done box; the default is the primary color.
  */
  color?: string;
  /**
  pills: a thin pill per mark with its letter written beneath, not inside. A mark
  with an empty label gets no letter, for a row that must never read as a score.
  */
  variant?: 'boxes' | 'pills';
  /**
  How tall a pill stands, as a CSS length from the theme's tokens; for a row with room to be read from across the room.
  */
  pillHeight?: string;
}

/**
A row of lettered boxes, one per day or month, for "keep a rhythm" and "stay
under" goals: filled when it happened, coral when it was missed, filled with a ring when it
was made up, dashed and struck through when it was skipped, and dotted and
empty when it was left out.
*/
export function MarkRow({ marks, label, color, variant = 'boxes', pillHeight }: MarkRowProperties) {
  // A made-up mark counts with the done ones; a skipped or left-out one counts with neither.
  const done = marks.filter((mark) => mark.state === 'done' || mark.state === 'caughtUp').length;
  const skipped = marks.filter((mark) => mark.state === 'skipped').length;
  const leftOut = marks.filter((mark) => mark.state === 'leftOut').length;
  // A row of many marks has boxes too small for a letter: it draws them bare.
  const isDense = marks.length > MOST_LETTERED;
  const said = [
    `${label}: ${String(done)} of ${String(marks.length)}`,
    ...(skipped > 0 ? [`${String(skipped)} Skipped`] : []),
    ...(leftOut > 0 ? [`${String(leftOut)} left out`] : []),
  ].join(', ');
  return (
    <Box
      className={pick(classes, 'root')}
      role="img"
      aria-label={said}
      mod={{ chars: Math.min(16, Math.max(1, ...marks.map((mark) => mark.label.length))) }}
      __vars={{
        ...(color && { '--mark-fill': color }),
        ...(pillHeight && { '--pill-height': pillHeight }),
        '--marks': String(Math.max(1, marks.length)),
        '--chars': String(Math.max(1, ...marks.map((mark) => mark.label.length))),
      }}
    >
      {marks.map((mark, index) =>
        variant === 'pills' ? (
          // Marks have no identity but their position.
          <Box key={index} className={pick(classes, 'column')}>
            <Box className={pick(classes, 'pill')} data-part="pill" data-state={mark.state} />
            {mark.label ? (
              <Box className={pick(classes, 'letter')} data-part="letter" data-state={mark.state}>
                {mark.label}
              </Box>
            ) : undefined}
          </Box>
        ) : (
          <Box key={index} className={pick(classes, 'mark')} data-state={mark.state}>
            {isDense || mark.label === '' ? null : (
              <span className={pick(classes, 'word')} data-part="word">
                {mark.label}
              </span>
            )}
          </Box>
        ),
      )}
    </Box>
  );
}
