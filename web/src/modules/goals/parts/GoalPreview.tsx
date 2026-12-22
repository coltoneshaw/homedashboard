import type { Goal, GoalTrack } from '@/lib/wire';
import { GoalCard } from './GoalCard';
import { GoalDrawing } from './GoalDrawing';

/**
Made-up content for the gallery: a goal and its number, never the family's own.
*/
const track: GoalTrack = {
  trackId: 0,
  fraction: 0.6,
  dueFraction: 0.5,
  health: 'on_track',
  healthLabel: 'On track',
  tone: 'good',
  standing: '12 of 20 books',
  standingInWords: '',
  hasReachedTarget: false,
  cells: [],
  series: [],
  amounts: { currentMilli: 12_000, targetMilli: 20_000 },
  can: { canLog: false, logPersonIds: [] },
};

const goal: Goal = {
  id: 0,
  seriesId: 0,
  containerId: 0,
  containerPath: [{ id: 0, name: 'Learning' }],
  title: 'Read 20 books',
  shortTitle: 'Books',
  typeKey: 'count',
  shape: 'total',
  frame: 'year',
  isStepsOrdered: false,
  unit: { kind: 'count', label: 'books', decimals: 0, stepMilli: 1000 },
  audience: 'household',
  tracking: 'shared',
  ownerIds: [],
  supportIds: [],
  state: 'active',
  startOn: '',
  isCatchUp: false,
  tracks: [track],
  drawings: ['boxes', 'bar'],
  can: { canManage: false, canLogByHand: false },
};

/**
The goal tile as the gallery shows it.
*/
export function GoalPreview() {
  return (
    <GoalCard goal={goal} track={track} owners={[]} standing={track.standing}>
      <GoalDrawing goal={goal} track={track} isFilling />
    </GoalCard>
  );
}
