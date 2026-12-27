import { formatQuantity } from '@/lib/quantity';
import type { Goal, GoalStep, GoalTrack } from '@/lib/wire';
import {
  BigNumber,
  Countdown,
  Filling,
  Ladder,
  MarkRow,
  PaceBar,
  Ring,
  Segments,
  Trend,
} from '@/shared/ds';
import type { TrendPoint } from '@/shared/ds';
import { GroupList } from './GroupList';
import { StepLines } from './StepLines';

/**
The most boxes a count is drawn as before it is better as a bar.
*/
const MOST_BOXES = 24;

interface GoalDrawingProperties {
  goal: Goal;
  /**
  The number to draw: one of the goal's tracks.
  */
  track: GoalTrack;
  /**
  What the goal is, for screen readers. Defaults to its title.
  */
  label?: string;
  /**
  The owner's color.
  */
  color?: string;
  size?: 'sm' | 'md' | 'lg';
  /**
  How to draw it, when the family chose something other than the usual
  picture. One the goal does not offer falls back to the usual.
  */
  display?: string;
  /**
  Grow or shrink the drawing to fill the space left in its tile. The tile must have a set height.
  */
  isFilling?: boolean;
  /**
  The goals under an overarching goal, for the list drawing.
  */
  parts?: readonly { id: string; title: string; track: GoalTrack }[];
  /**
  A checklist's steps, for the list drawing. Left out, a checklist is drawn as how far it is.
  */
  steps?: readonly GoalStep[];
}

/**
What a cell is called in a row of marks.
*/
const markStates = { done: 'done', open: 'open', past: 'missed', off: 'skipped' } as const;

function stepState(isDone: boolean, isNow: boolean): 'done' | 'now' | 'open' {
  if (isDone) return 'done';
  return isNow ? 'now' : 'open';
}

/**
The drawings a goal offers, the usual one first: what the server sent.
*/
function drawingsOf(goal: Goal): readonly string[] {
  return goal.drawings.length > 0 ? goal.drawings : ['bar'];
}

/**
Whether a goal's number is a share of something with no amount to show.
*/
function isShareOnly(goal: Goal): boolean {
  return goal.unit.kind === 'money' || goal.unit.kind === 'percent';
}

/**
The picture of a goal. The goal's `drawings` says what it may be drawn as
and `display` picks one of them. One component, so every goal is drawn the
same way everywhere. Money is only ever drawn as how far, never an amount.
*/
export function GoalDrawing({ isFilling = false, ...properties }: GoalDrawingProperties) {
  const drawing = <Drawn {...properties} />;
  return isFilling ? <Filling>{drawing}</Filling> : drawing;
}

function Drawn({
  goal,
  track,
  label = goal.title,
  color,
  size = 'md',
  display,
  parts = [],
  steps = [],
}: Omit<GoalDrawingProperties, 'isFilling'>) {
  const tint = color ? { color } : {};
  const allowed = drawingsOf(goal);
  const chosen = display && allowed.includes(display) ? display : (allowed[0] ?? 'bar');
  const percent = Math.round((track.fraction ?? 0) * 100);
  const pace = track.dueFraction === undefined ? {} : { pace: Math.round(track.dueFraction * 100) };
  const isOver = track.health === 'over';
  switch (chosen) {
    case 'boxes': {
      const target = Number(formatQuantity(track.amounts?.targetMilli ?? 0, 0));
      if (target < 1 || isShareOnly(goal)) return null;
      const filled = Number(formatQuantity(track.amounts?.currentMilli ?? 0, 0));
      return target > MOST_BOXES ? (
        <PaceBar value={percent} {...pace} label={label} size={size} />
      ) : (
        <Segments
          total={target}
          filled={Math.min(filled, target)}
          label={label}
          size={size}
          {...tint}
        />
      );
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
      // A dot where a new month starts, and on the latest point.
      const points: TrendPoint[] = track.series.map((point, index, all) => ({
        label: point.on,
        value: Math.round((point.fraction ?? 0) * 100),
        isMarked:
          index === all.length - 1 || point.on.slice(0, 7) !== all[index - 1]?.on.slice(0, 7),
      }));
      return (
        <Trend
          points={points.length > 0 ? points : [{ label: 'Now', value: percent }]}
          label={label}
          {...pace}
          {...tint}
        />
      );
    }
    case 'days':
    case 'periods': {
      return (
        <MarkRow
          marks={track.cells.map((cell) => ({
            label: cell.label,
            state: markStates[cell.state],
          }))}
          label={label}
          {...tint}
        />
      );
    }
    case 'ladder': {
      const at = track.cells.findIndex((cell) => cell.state !== 'done');
      return (
        <Ladder
          steps={track.cells.map((cell, index) => ({
            label: cell.label,
            height: (index + 1) / track.cells.length,
            state: stepState(cell.state === 'done', index === at),
          }))}
          label={label}
          {...tint}
        />
      );
    }
    case 'list': {
      if (steps.length > 0) return <StepLines steps={steps} />;
      // A checklist the reader's list did not bring the steps of: how far it is, from the same server number.
      if (goal.shape === 'steps') {
        return <PaceBar value={percent} {...pace} label={label} size={size} {...tint} />;
      }
      return <GroupList parts={parts} />;
    }
    case 'countdown': {
      return <Countdown count={goal.daysLeft ?? 0} unit="days" until={`until ${goal.title}`} />;
    }
    default: {
      if (isShareOnly(goal)) return <BigNumber big={`${percent}%`} small="of the way" />;
      const current = Number(formatQuantity(track.amounts?.currentMilli ?? 0, 0));
      // The words beside the number are the server's; with none, nothing is drawn beside it.
      return <BigNumber big={String(current)} small={track.amounts?.beside ?? ''} />;
    }
  }
}
