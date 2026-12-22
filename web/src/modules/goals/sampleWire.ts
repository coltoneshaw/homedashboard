import type { Goal as WireGoal, GoalCell, GoalTrack } from '@/lib/wire';
import { displaysFor, goalPace, goalPercent, goalStanding } from './parts/goalProgress';
import type { GoalProgress, GoalStatusName } from './parts/goalProgress';
import type { Goal } from './goalsFixtures';
import { hasHistory } from './goalDisplay';

/**
A sample goal as the server would send it, so the parts that draw wire goals
can draw the sample screens until they read real data. Goes with the sample
stores.
*/
export function wireOf(goal: Goal): {
  goal: WireGoal;
  track: GoalTrack;
  parts: readonly { id: string; title: string; status: GoalStatusName }[];
} {
  const { progress } = goal;
  const percent = goalPercent(progress);
  const pace = goalPace(progress);
  const cells = cellsOf(progress);
  const isDone = goal.status === 'done';
  const track: GoalTrack = {
    trackId: 0,
    ...(percent !== undefined && { fraction: percent / 100 }),
    ...((progress.kind === 'number' || progress.kind === 'limit') &&
      (progress.pace === undefined ? {} : { dueFraction: progress.pace / 100 })),
    ...(pace && {
      pace: {
        text: pace,
        textInWords: pace,
        short: pace,
        shareMilli: 0,
        dueMilli: 0,
        shortBy: 0,
      },
    }),
    health: healthOf(goal.status),
    healthLabel: '',
    tone: 'quiet',
    standing: goalStanding(progress),
    standingInWords: '',
    hasReachedTarget: isDone,
    cells,
    series: (goal.history ?? []).map((point) => ({
      on: point.label,
      valueMilli: 0,
      fraction: point.value / 100,
    })),
    ...(progress.kind === 'number' && {
      amounts: {
        currentMilli: progress.value * 1000,
        targetMilli: progress.target * 1000,
      },
    }),
    can: { canLog: false, logPersonIds: [] },
  };
  const wire: WireGoal = {
    id: 0,
    seriesId: 0,
    containerId: 0,
    containerPath: [{ id: 0, name: goal.pillar }],
    title: goal.title,
    shortTitle: goal.title,
    typeKey: progress.kind === 'limit' ? 'limit' : progress.kind,
    shape: shapeOf(progress),
    frame: 'open',
    isStepsOrdered: false,
    unit: {
      kind: progress.kind === 'number' ? (progress.isPercentOnly ? 'money' : 'count') : 'percent',
      label: progress.kind === 'number' ? progress.unit : '',
      decimals: 0,
      stepMilli: 1000,
    },
    audience: goal.ownerIds.length === 0 ? 'household' : 'people',
    tracking: 'shared',
    ownerIds: [...goal.ownerIds],
    supportIds: [],
    state: isDone ? 'done' : 'active',
    startOn: '',
    ...(progress.kind === 'countdown' && { daysLeft: progress.count }),
    isCatchUp: false,
    tracks: [track],
    drawings: displaysFor(progress, hasHistory(goal)).map((display) =>
      display === 'number' && progress.kind === 'countdown' ? 'countdown' : wireDisplay(display),
    ),
    can: { canManage: false, canLogByHand: false },
  };
  return { goal: wire, track, parts: progress.kind === 'group' ? progress.parts : [] };
}

/**
The name a drawing has on the wire: the sample "marks" are "days".
*/
export function wireDisplay(display: string): string {
  return display === 'marks' ? 'days' : display;
}

function healthOf(status: GoalStatusName): GoalTrack['health'] {
  return status === 'on-track' || status === 'done' ? 'on_track' : status;
}

function shapeOf(progress: GoalProgress): WireGoal['shape'] {
  switch (progress.kind) {
    case 'plan': {
      return 'steps';
    }
    case 'countdown': {
      return 'date';
    }
    case 'limit':
    case 'group': {
      return 'level';
    }
    case 'number':
    case 'rhythm':
    case 'time': {
      return 'total';
    }
  }
}

function cellsOf(progress: GoalProgress): GoalCell[] {
  if (progress.kind === 'rhythm' || progress.kind === 'time') {
    return progress.marks.map((mark) => ({
      label: mark.label,
      state: { done: 'done', missed: 'past', now: 'open', open: 'open' }[
        mark.state
      ] as GoalCell['state'],
    }));
  }
  if (progress.kind === 'plan') {
    return progress.steps.map((step) => ({
      label: step.label,
      state: step.state === 'done' ? 'done' : 'open',
    }));
  }
  return [];
}
