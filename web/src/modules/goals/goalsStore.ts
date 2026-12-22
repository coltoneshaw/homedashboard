import { useSyncExternalStore } from 'react';
import { useFollowable, useNow } from '@/shared/board';
import type { Metric } from '@/shared/board';
import { goalPercent } from '@/shared/ds';
import type { GoalProgress, GoalSettingsChange, GoalStatusName } from '@/shared/ds';
import { sampleGoals } from './goalsFixtures';
import type { Goal } from './goalsFixtures';
import { goalsOn } from './sampleDays';

const state = { goals: sampleGoals, next: 1 };
const listeners = new Set<() => void>();

function set(next: readonly Goal[]) {
  state.goals = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
What logging does for a goal, in words. Nothing when the goal has nothing to log by hand.
*/
export function logLabel(progress: GoalProgress): string | undefined {
  switch (progress.kind) {
    case 'number': {
      return progress.isPercentOnly || progress.value >= progress.target
        ? undefined
        : `Log one of the ${progress.unit}`;
    }
    case 'rhythm': {
      return progress.marks.some((mark) => mark.state === 'now') ? 'Mark this one done' : undefined;
    }
    case 'time': {
      return 'We had one';
    }
    case 'plan': {
      const now = progress.steps.find((step) => step.state === 'now');
      return now ? `Finish ${now.label}` : undefined;
    }
    case 'limit':
    case 'group':
    case 'countdown': {
      return undefined;
    }
  }
}

/**
A goal's progress after logging once.
*/
function logged(progress: GoalProgress): GoalProgress {
  switch (progress.kind) {
    case 'number': {
      return { ...progress, value: Math.min(progress.value + 1, progress.target) };
    }
    case 'rhythm': {
      return {
        ...progress,
        marks: progress.marks.map((mark) =>
          mark.state === 'now' ? { ...mark, state: 'done' as const } : mark,
        ),
      };
    }
    case 'time': {
      const { planned: _planned, ...kept } = progress;
      return {
        ...kept,
        weeksSince: 0,
        marks: progress.marks.map((mark) =>
          mark.state === 'now' ? { ...mark, state: 'done' as const } : mark,
        ),
      };
    }
    case 'plan': {
      const at = progress.steps.findIndex((step) => step.state === 'now');
      return {
        ...progress,
        steps: progress.steps.map((step, index) => {
          if (index === at) return { ...step, state: 'done' as const };
          if (index === at + 1) return { ...step, state: 'now' as const };
          return step;
        }),
      };
    }
    case 'limit':
    case 'group':
    case 'countdown': {
      return progress;
    }
  }
}

function nextId() {
  state.next += 1;
  return `new-${state.next}`;
}

/**
Adds a goal and returns its id, so whoever added it can put its tile on a board.
*/
function add(goal: Omit<Goal, 'id' | 'log'>): string {
  const id = nextId();
  set([...state.goals, { ...goal, id, log: [] }]);
  return id;
}

function update(
  id: string,
  { due, why, ...changes }: Pick<Goal, 'title' | 'pillar' | 'ownerIds' | 'status' | 'due' | 'why'>,
) {
  set(
    state.goals.map((goal) => {
      if (goal.id !== id) return goal;
      // An emptied field is removed, not kept as an empty string.
      const { due: _due, why: _why, ...kept } = goal;
      return { ...kept, ...changes, ...(due && { due }), ...(why && { why }) };
    }),
  );
}

/**
Changes how one goal shows: its drawing, what it follows, what it sits
under and whether it stays behind the PIN. Its shape and the boards it is
on belong to those boards, not to the goal.
*/
function configure(
  id: string,
  { groupId, linkId, size: _size, isOnHome: _isOnHome, ...change }: GoalSettingsChange,
) {
  set(
    state.goals.map((found) => {
      if (found.id !== id) return found;
      const goal = linkId === undefined ? found : relinked(found, linkId);
      if (groupId === undefined) return { ...goal, ...change };
      const { parentId: _parentId, ...kept } = goal;
      return { ...kept, ...change, ...(groupId && { parentId: groupId }) };
    }),
  );
}

/**
Moves a goal to just before another one, or to the end.
*/
function moveBefore(id: string, beforeId?: string) {
  const moving = state.goals.find((goal) => goal.id === id);
  if (!moving || id === beforeId) return;
  const rest = state.goals.filter((goal) => goal.id !== id);
  const at = beforeId === undefined ? -1 : rest.findIndex((goal) => goal.id === beforeId);
  set(at === -1 ? [...rest, moving] : [...rest.slice(0, at), moving, ...rest.slice(at)]);
}

function remove(id: string) {
  set(
    state.goals
      .filter((goal) => goal.id !== id)
      .map((goal) => {
        if (goal.parentId !== id) return goal;
        // What sat under a removed group stands alone again.
        const { parentId: _parentId, ...kept } = goal;
        return kept;
      }),
  );
}

/**
A goal following something else, or back in the family's own hands.
*/
function relinked(goal: Goal, linkId: string): Goal {
  const { linkId: _linkId, ...kept } = goal;
  return linkId === '' ? kept : { ...kept, linkId };
}

/**
Gives each goal that follows something its number, status and history from there.
*/
function withLinks(goals: readonly Goal[], metrics: readonly Metric[]): readonly Goal[] {
  return goals.map((goal) => {
    const link = metrics.find((metric) => metric.id === goal.linkId);
    if (!link) return goal;
    const { progress, status, history } = link;
    return { ...goal, progress, status, ...(history && { history }) };
  });
}

function statusOf(parts: readonly { status: GoalStatusName }[]): GoalStatusName {
  if (parts.some((part) => part.status === 'behind')) return 'behind';
  return parts.some((part) => part.status === 'push') ? 'push' : 'on-track';
}

/**
Fills each overarching goal with the goals under it, and takes its status from theirs.
*/
function withGroups(goals: readonly Goal[]): readonly Goal[] {
  return goals.map((goal) => {
    if (goal.progress.kind !== 'group') return goal;
    const parts = goals
      .filter((each) => each.parentId === goal.id)
      .map((each) => {
        const percent = each.isParentsOnly === true ? undefined : goalPercent(each.progress);
        return {
          id: each.id,
          title: each.title,
          status: each.status,
          ...(percent !== undefined && { percent }),
        };
      });
    return {
      ...goal,
      status: parts.length === 0 ? goal.status : statusOf(parts),
      progress: { kind: 'group', parts },
    };
  });
}

function log(id: string) {
  set(
    state.goals.map((goal) => {
      if (goal.id !== id) return goal;
      const label = logLabel(goal.progress);
      if (label === undefined) return goal;
      return {
        ...goal,
        progress: logged(goal.progress),
        log: [{ id: nextId(), when: 'Today', text: label }, ...goal.log],
      };
    }),
  );
}

/**
Puts the goals back to the sample they start with. For tests.
*/
export function resetGoals() {
  state.next = 1;
  set(sampleGoals);
}

/**
The family's goals, shared by every screen until the Goals endpoints
exist: they last while the app is open and start again on reload.
While `isFollowing` is false nothing a goal follows is asked for (a sheet
kept mounted on every screen but not open), and a followed goal is drawn
from what is already known.
*/
export function useGoals(isFollowing = true) {
  const now = useNow();
  const stored = useSyncExternalStore(subscribe, () => state.goals);
  const metrics = useFollowable(isFollowing);
  const linkOf = (linkId: string | undefined) => metrics.find((metric) => metric.id === linkId);
  return {
    goals: withGroups(withLinks(goalsOn(stored, now.today), metrics)),
    /**
    Everything on the dashboard a goal can follow, from whichever modules are switched on.
    */
    links: metrics,
    linkOf,
    add,
    update,
    remove,
    configure,
    moveBefore,
    log: (id: string) => {
      // A goal that follows something has nothing to log by hand.
      if (!linkOf(stored.find((goal) => goal.id === id)?.linkId)) log(id);
    },
  };
}
