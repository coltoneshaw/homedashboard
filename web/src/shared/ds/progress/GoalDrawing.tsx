import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import { BigNumber } from './BigNumber';
import { Countdown } from './Countdown';
import classes from './GoalDrawing.module.css';
import { displaysFor, goalPercent } from './goalProgress';
import type { GoalDisplay, GoalProgress } from './goalProgress';
import { GroupList } from './GroupList';
import { Ladder } from './Ladder';
import { MarkRow } from './MarkRow';
import { PaceBar } from './PaceBar';
import { Ring } from './Ring';
import { Segments } from './Segments';
import { Trend } from './Trend';
import type { TrendPoint } from './Trend';

interface GoalDrawingProperties {
  progress: GoalProgress;
  /**
  What the goal is, for screen readers.
  */
  label: string;
  /**
  The owner's colour.
  */
  color?: string;
  size?: 'sm' | 'md' | 'lg';
  /**
  How to draw it, when the family chose something other than the usual
  picture for its kind. One the kind cannot be drawn as falls back to the usual.
  */
  display?: GoalDisplay;
  /**
  How far along it was over time, oldest first. Needed for a chart.
  */
  history?: readonly TrendPoint[];
  /**
  Grow or shrink the drawing to fill the space left in its tile. The tile must have a set height.
  */
  isFilling?: boolean;
}

/**
The picture of a goal. Its kind decides the usual picture (boxes or a bar
for a number, marks for a rhythm, steps for a plan, a list for a group) and
`display` can swap it for another the kind allows: a ring, a chart over
time, one big number. One component, so every goal is drawn the same way
everywhere.
*/
export function GoalDrawing({ isFilling = false, ...properties }: GoalDrawingProperties) {
  const drawing = <Drawn {...properties} />;
  return isFilling ? <Box className={pick(classes, 'fill')}>{drawing}</Box> : drawing;
}

function Drawn({
  progress,
  label,
  color,
  size = 'md',
  display,
  history,
}: Omit<GoalDrawingProperties, 'isFilling'>) {
  const tint = color ? { color } : {};
  const allowed = displaysFor(progress, history !== undefined && history.length > 1);
  const chosen = display && allowed.includes(display) ? display : (allowed[0] ?? 'number');
  const percent = goalPercent(progress) ?? 0;
  const isOver = progress.kind === 'limit' && progress.used >= 100;
  const pace =
    (progress.kind === 'number' || progress.kind === 'limit') && progress.pace !== undefined
      ? { pace: progress.pace }
      : {};
  switch (chosen) {
    case 'boxes': {
      return progress.kind === 'number' ? (
        <Segments
          total={progress.target}
          filled={progress.value}
          label={label}
          size={size}
          {...tint}
        />
      ) : null;
    }
    case 'bar': {
      return (
        <PaceBar
          value={percent}
          {...pace}
          label={label}
          size={size}
          {...(isOver ? { color: 'coral' } : {})}
        />
      );
    }
    case 'ring': {
      return (
        <Ring
          value={percent}
          label={label}
          {...(isOver ? { color: 'var(--mantine-color-coral-filled)' } : tint)}
        />
      );
    }
    case 'trend': {
      return (
        <Trend
          points={history ?? [{ label: 'Now', value: percent }]}
          label={label}
          {...pace}
          {...tint}
        />
      );
    }
    case 'marks': {
      return progress.kind === 'rhythm' || progress.kind === 'time' ? (
        <MarkRow marks={progress.marks} label={label} {...tint} />
      ) : null;
    }
    case 'ladder': {
      return progress.kind === 'plan' ? (
        <Ladder steps={progress.steps} label={label} {...tint} />
      ) : null;
    }
    case 'list': {
      return progress.kind === 'group' ? <GroupList parts={progress.parts} /> : null;
    }
    case 'number': {
      if (progress.kind === 'countdown') {
        return <Countdown count={progress.count} unit={progress.unit} until={progress.until} />;
      }
      if (progress.kind === 'number' && !progress.isPercentOnly) {
        return (
          <BigNumber
            big={String(progress.value)}
            small={`of ${progress.target} ${progress.unit}`}
          />
        );
      }
      return (
        <BigNumber
          big={`${percent}%`}
          small={progress.kind === 'limit' ? 'of the limit' : 'of the way'}
        />
      );
    }
  }
}
