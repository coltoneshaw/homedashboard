import type { GoalViz } from '@/lib/wire';
import { Countdown } from './Countdown';
import { DayRow } from './DayRow';
import classes from './GoalVizView.module.css';
import { Ladder } from './Ladder';
import { MonthRow } from './MonthRow';
import { SegmentBar } from './SegmentBar';
import { cx } from './cx';

interface GoalVizViewProperties {
  viz: GoalViz;
  /**
  The primary person's colour; left out for a couple or family goal, which fills dark.
  */
  personColor?: string | undefined;
  size: 'card' | 'big';
}

/**
Draws a goal's progress the way its kind is drawn: boxes, a week of days, a
year of months, a ladder, a countdown, or just words. The server has already
decided what to draw; this decides nothing.
*/
export function GoalVizView({ viz, personColor, size }: GoalVizViewProperties) {
  const side =
    viz.text === '' ? undefined : <span className={cx(classes, 'side')}>{viz.text}</span>;
  switch (viz.type) {
    case 'boxes': {
      return (
        <SegmentBar
          total={viz.total}
          filled={viz.filled}
          size={size}
          fill={personColor === undefined ? 'dark' : 'person'}
          personColor={personColor}
        />
      );
    }
    case 'days': {
      return (
        <div className={cx(classes, 'row')}>
          <DayRow cells={viz.cells} personColor={personColor} />
          {side}
        </div>
      );
    }
    case 'months': {
      return <MonthRow cells={viz.cells} />;
    }
    case 'ladder': {
      return (
        <Ladder
          cells={viz.cells}
          personColor={personColor}
          size={size === 'big' ? 'chart' : 'card'}
          showLabels={size === 'big'}
        />
      );
    }
    case 'countdown': {
      return <Countdown value={viz.value} unit={viz.unit} side={viz.text} size={size} />;
    }
    case 'text': {
      return <p className={cx(classes, 'text', size)}>{viz.text}</p>;
    }
  }
}
