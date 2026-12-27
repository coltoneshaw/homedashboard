import { useFamily, useFrame } from '@/shared/board';
import type { Goal, GoalTrack } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { trackOf } from '../oneGoal/goalFacts';
import { useListedGoal } from '../oneGoal/oneGoalSettings';
import { GoalCard } from './GoalCard';
import { GoalDrawing } from './GoalDrawing';
import { previewGoal, previewTrack } from './previewGoal';

const ladder: GoalTrack = {
  ...previewTrack,
  fraction: 0.5,
  standing: '2 of 4 steps',
  amounts: { currentMilli: 2000, targetMilli: 4000, beside: 'of 4 books' },
  cells: [
    { label: 'One', state: 'done' },
    { label: 'Two', state: 'done' },
    { label: 'Three', state: 'open' },
    { label: 'Four', state: 'open' },
  ] as GoalTrack['cells'],
};

const countdown: GoalTrack = { ...previewTrack, standing: '12 days to go' };

/**
What each size of goal tile is for, drawn with a goal that is no family's: a number to reach, a day to look forward to, a plan in steps.
*/
const shapes: Partial<Record<TileSize, { goal: Goal; track: GoalTrack }>> & {
  '1x1': { goal: Goal; track: GoalTrack };
} = {
  '1x1': { goal: previewGoal, track: previewTrack },
  '2x1': {
    goal: {
      ...previewGoal,
      title: 'A day to look forward to',
      shape: 'date',
      daysLeft: 12,
      drawings: ['countdown'],
      tracks: [countdown],
    },
    track: countdown,
  },
  '2x2': {
    goal: {
      ...previewGoal,
      title: 'A plan, step by step',
      shape: 'steps',
      drawings: ['ladder'],
      tracks: [ladder],
    },
    track: ladder,
  },
};

/**
A listed goal's own card, with its owners' faces.
*/
function ListedGoalCard({ goal }: { goal: Goal }) {
  const { people } = useFamily();
  const track = trackOf(goal);
  if (!track) return null;
  return (
    <GoalCard
      goal={goal}
      track={track}
      owners={people.filter((person) => goal.ownerIds.includes(person.id))}
      standing={track.standing}
    >
      <GoalDrawing goal={goal} track={track} isFilling />
    </GoalCard>
  );
}

/**
The goal tile as the gallery shows it: the card's own goal, from the list the gallery read; for a card that names none, the tile at the size it is offered at, so a plan reads as a plan and a count as a count.
*/
export function GoalPreview({ settings }: { settings: { seriesId: number } }) {
  const size = useFrame()?.placement.size ?? '1x1';
  const listed = useListedGoal(settings.seriesId);
  if (listed) return <ListedGoalCard goal={listed} />;
  const { goal, track } = shapes[size] ?? shapes['1x1'];
  return (
    <GoalCard goal={goal} track={track} owners={[]} standing={track.standing}>
      <GoalDrawing goal={goal} track={track} isFilling />
    </GoalCard>
  );
}
