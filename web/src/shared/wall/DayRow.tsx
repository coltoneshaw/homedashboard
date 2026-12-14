import type { VizCell } from '@/lib/wire';
import classes from './DayRow.module.css';
import { personStyle } from './cssVariables';
import { cx } from './cx';

const WEEKDAYS = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const STATE_WORDS: Partial<Record<VizCell['state'], string>> = {
  done: 'done',
  planned: 'planned',
};

interface DayRowProperties {
  /**
  One cell per day, Monday first. `done` fills dark, `planned` in the person's colour.
  */
  cells: VizCell[];
  personColor?: string | undefined;
  /**
  Makes each day a button: tapping one logs or un-logs that day.
  */
  onToggle?: ((index: number) => void) | undefined;
}

/**
A week as seven lettered boxes, for a keep-a-rhythm goal.
*/
export function DayRow({ cells, personColor, onToggle }: DayRowProperties) {
  const isNamed = cells.length === WEEKDAYS.length;
  return (
    <div className={cx(classes, 'root')} style={personStyle(personColor)}>
      {cells.map((cell, index) => {
        const day = (isNamed ? WEEKDAYS[index] : undefined) ?? cell.label;
        const word = STATE_WORDS[cell.state];
        const label = word === undefined ? day : `${day}, ${word}`;
        const className = cx(
          classes,
          'cell',
          cell.state === 'done' && 'done',
          cell.state === 'planned' && 'planned',
        );
        if (onToggle === undefined) {
          return (
            <span key={index} role="img" aria-label={label} className={className}>
              {cell.label}
            </span>
          );
        }
        return (
          <button
            key={index}
            type="button"
            aria-label={label}
            aria-pressed={cell.state === 'done'}
            className={className}
            onClick={() => {
              onToggle(index);
            }}
          >
            {cell.label}
          </button>
        );
      })}
    </div>
  );
}
