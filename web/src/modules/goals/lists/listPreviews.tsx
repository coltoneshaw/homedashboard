import { WidgetTile } from '@/shared/board';
import { personColours } from '@/shared/ds';
import type { Goal, GoalEntry, GoalTrack } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import type { Who } from './goalLines';
import { ActivityView } from './ActivityTile';
import { AllGoalsView } from './AllGoalsTile';
import { DueView } from './DueTile';

/**
Made-up content for the gallery: goals and entries no family has.
*/
const TODAY = '2026-12-14';

const people: readonly Who[] = [
  { id: 1, name: 'Alex', color: personColours[0].value },
  { id: 2, name: 'Jo', color: personColours[1].value },
];

function track(id: number, over: Partial<GoalTrack> = {}): GoalTrack {
  return {
    trackId: id,
    health: 'on_track',
    healthLabel: 'On track',
    tone: 'calm',
    standing: '2 of 3 this week',
    standingInWords: '',
    hasReachedTarget: false,
    cells: [],
    series: [],
    amounts: { currentMilli: 2000, targetMilli: 3000, beside: 'of 3 books' },
    can: { canLog: false, logPersonIds: [] },
    ask: {
      text: '1 more by Sunday',
      textInWords: '',
      short: '1 more by Sunday',
      by: '2026-12-20',
      isTickable: false,
    },
    ...over,
  };
}

function made(id: number, title: string, ownerIds: number[], over: Partial<Goal> = {}): Goal {
  return {
    id,
    seriesId: id,
    containerId: 1,
    createdAt: '2027-01-01T00:00:00Z',
    containerPath: [{ id: 1, name: 'Our year' }],
    title,
    shortTitle: title,
    isUnderPlus: false,
    typeKey: 'habit',
    shape: 'level',
    frame: 'repeating',
    isStepsOrdered: false,
    unit: { kind: 'count', label: 'min', decimals: 0, stepMilli: 1000 },
    audience: ownerIds.length === 0 ? 'household' : 'people',
    tracking: 'shared',
    ownerIds,
    supportIds: [],
    state: 'active',
    startOn: '2026-01-01',
    isCatchUp: false,
    tracks: [track(id)],
    drawings: [],
    can: { canManage: false, canLogByHand: false, canSwitchToHand: false, canSkip: false },
    ...over,
  };
}

const goals: readonly Goal[] = [
  made(1, 'Run three times a week', [1]),
  made(2, 'Practice piano', [2], {
    tracks: [track(2, { health: 'behind', healthLabel: 'Behind' })],
  }),
  made(3, 'Family dinner out', [], {
    tracks: [
      track(3, {
        ask: {
          text: 'Plan one by Dec 31',
          textInWords: '',
          short: 'Plan one by Dec 31',
          by: '2026-12-31',
          isTickable: true,
        },
      }),
    ],
  }),
  made(4, 'Read twelve books', [1, 2]),
];

function entry(
  id: number,
  goalId: number,
  personId: number | undefined,
  hour: number,
  day: string,
  note = '',
): GoalEntry {
  return {
    id,
    trackId: goalId,
    on: day,
    valueMilli: 10_000,
    ...(personId !== undefined && { personId }),
    note,
    detail: {},
    origin: 'hand',
    isVoided: false,
    canVoid: false,
    enteredAt: `${day}T${String(hour).padStart(2, '0')}:10:00Z`,
    goalId,
    goalTitle: goals.find((goal) => goal.id === goalId)?.title ?? '',
  };
}

const entries: readonly GoalEntry[] = [
  entry(1, 2, 2, 14, TODAY),
  entry(2, 1, 1, 13, TODAY),
  entry(3, 4, 2, 22, '2026-12-13'),
  entry(4, 3, undefined, 17, '2026-12-12', 'Tree up'),
];

function Sized({
  label,
  size,
  children,
}: {
  label: string;
  size: TileSize;
  children: (size: TileSize) => React.ReactNode;
}) {
  return <WidgetTile label={label}>{children(size)}</WidgetTile>;
}

/**
The gallery's drawing of Our goals.
*/
export function AllGoalsPreview() {
  return (
    <Sized label="Our goals" size="2x1">
      {(size) => <AllGoalsView goals={goals} size={size} people={people} />}
    </Sized>
  );
}

/**
The gallery's drawing of Still to do.
*/
export function DuePreview() {
  return (
    <Sized label="Still to do" size="2x1">
      {(size) => (
        <DueView goals={goals} entries={entries} size={size} people={people} today={TODAY} />
      )}
    </Sized>
  );
}

/**
The gallery's drawing of Lately.
*/
export function ActivityPreview() {
  return (
    <Sized label="Lately" size="2x1">
      {(size) => (
        <ActivityView
          entries={entries}
          size={size}
          goals={goals}
          people={people}
          timezone="America/Chicago"
          today={TODAY}
        />
      )}
    </Sized>
  );
}
