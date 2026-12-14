import type { VizCell } from '@/lib/wire';
import classes from './Ladder.module.css';
import { personStyle } from './cssVariables';
import { cx } from './cx';

interface LadderProperties {
  /**
  One bar per step, `height` 0 to 100. `done` fills in the person's colour (or
  dark for a shared goal), `current` is dark, anything else is still to come.
  */
  cells: VizCell[];
  personColor?: string | undefined;
  /**
  `card` is the small drawing on a goal card; `chart` fills the block it is in.
  */
  size: 'card' | 'chart';
  /**
  Writes each step's label under its bar.
  */
  showLabels?: boolean;
}

/**
A plan as rising bars, for a follow-a-plan goal: the weeks of a training plan,
the steps to riding a bike.
*/
export function Ladder({ cells, personColor, size, showLabels = false }: LadderProperties) {
  const done = cells.filter((cell) => cell.state === 'done').length;
  return (
    <div
      role="img"
      aria-label={`${done} of ${cells.length} steps done`}
      className={cx(classes, 'root', size)}
      style={personStyle(personColor)}
    >
      {cells.map((cell, index) => (
        <span key={index} className={cx(classes, 'step')}>
          <span className={cx(classes, 'track')}>
            <span
              className={cx(
                classes,
                'bar',
                cell.state === 'done' && 'done',
                cell.state === 'current' && 'current',
              )}
              style={{ height: `${Math.max(0, Math.min(cell.height, 100))}%` }}
            />
          </span>
          {showLabels && (
            <span className={cx(classes, 'label', cell.state === 'current' && 'currentLabel')}>
              {cell.label}
            </span>
          )}
        </span>
      ))}
    </div>
  );
}
