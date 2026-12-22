import type { Goal, GoalRollup, GoalTrack } from '@/lib/wire';
import type { FamilyPerson as Person } from '@/shared/board';

/**
Statuses that ask someone to look: a push, behind, or over a cap.
*/
const LOOK = new Set<GoalTrack['health']>(['push', 'behind', 'over']);

/**
Whether a number needs a look.
*/
function isLooked(track: GoalTrack): boolean {
  return LOOK.has(track.health);
}

/**
How many numbers stand each way, from the server's own counts.
*/
export function standings(rollup: GoalRollup) {
  const { onTrack, push, behind, over, none } = rollup.counts;
  const look = push + behind + over;
  return { onTrack, look, none, total: onTrack + look + none };
}

/**
One square per number, in the order on track, no status, needs a look.
*/
export function squaresOf(rollup: GoalRollup): ('good' | 'quiet' | 'attention')[] {
  const { onTrack, look, none } = standings(rollup);
  return [
    ...Array.from({ length: onTrack }, () => 'good' as const),
    ...Array.from({ length: none }, () => 'quiet' as const),
    ...Array.from({ length: look }, () => 'attention' as const),
  ];
}

/**
The number a goal is drawn by: the one that most needs a look, else the first.
*/
export function worstTrack(goal: Goal): GoalTrack | undefined {
  return goal.tracks.find((track) => isLooked(track)) ?? goal.tracks[0];
}

/**
What is next for a number, in the goal's own short words.
*/
export function nextOf(track: GoalTrack | undefined): string {
  if (!track) return '';
  const text = track.ask?.text ?? '';
  return text === '' ? track.standing : text;
}

/**
The goals with a number that needs a look.
*/
export function goalsNeedingLook(goals: readonly Goal[]): Goal[] {
  return goals.filter((goal) => goal.tracks.some((track) => isLooked(track)));
}

/**
Who a goal is for: its owners, or nobody when it is the whole household's.
*/
export function ownersOf(goal: Goal, people: readonly Person[]): Person[] {
  return goal.audience === 'household'
    ? []
    : people.filter((person) => goal.ownerIds.includes(person.id));
}

interface Group {
  key: string;
  name: string;
  person?: Person;
  goals: Goal[];
}

/**
The goals by who they are for: Together first, then each person who has some.
*/
export function groupsOf(goals: readonly Goal[], people: readonly Person[]): Group[] {
  const together = goals.filter((goal) => ownersOf(goal, people).length === 0);
  const groups: Group[] = [];
  if (together.length > 0) groups.push({ key: 'together', name: 'Together', goals: together });
  for (const person of people) {
    const mine = goals.filter((goal) => ownersOf(goal, people).some((o) => o.id === person.id));
    if (mine.length > 0)
      groups.push({ key: String(person.id), name: person.name, person, goals: mine });
  }
  return groups;
}

/**
The numbers of a group's goals that are the group's own: a person's own number on a goal each keeps, else every number.
*/
export function tracksOf(group: Group): GoalTrack[] {
  return group.goals.flatMap((goal) => {
    const own = goal.tracks.filter((track) => track.personId === group.person?.id);
    return group.person && own.length > 0 ? own : goal.tracks;
  });
}

export interface Streak {
  key: string;
  title: string;
  count: number;
  best: number;
  label: string;
  owners: Person[];
  isNewBest: boolean;
}

/**
Every streak going, longest first.
*/
export function streaksOf(goals: readonly Goal[], people: readonly Person[]): Streak[] {
  const found: Streak[] = [];
  for (const goal of goals) {
    for (const track of goal.tracks) {
      const streak = track.streak;
      if (!streak || streak.count <= 0) continue;
      const own = people.filter((person) => person.id === track.personId);
      found.push({
        key: String(track.trackId),
        title: goal.shortTitle || goal.title,
        count: streak.count,
        best: streak.best,
        label: streak.label,
        owners: own.length > 0 ? own : ownersOf(goal, people),
        isNewBest: streak.count > 1 && streak.count >= streak.best,
      });
    }
  }
  return found.toSorted((a, b) => b.count - a.count);
}

export interface DateItem {
  key: number;
  title: string;
  on: string;
  daysLeft: number;
  isDate: boolean;
  next: string;
}

/**
The goals with a day still ahead, soonest first.
*/
export function datesOf(goals: readonly Goal[]): DateItem[] {
  const found: DateItem[] = [];
  for (const goal of goals) {
    if (goal.dueOn !== undefined && goal.daysLeft !== undefined && goal.daysLeft >= 0) {
      found.push({
        key: goal.id,
        title: goal.title,
        on: goal.dueOn,
        daysLeft: goal.daysLeft,
        isDate: goal.shape === 'date',
        next: goal.tracks.find((track) => track.ask)?.ask?.text ?? '',
      });
    }
  }
  return found.toSorted((a, b) => a.daysLeft - b.daysLeft);
}
