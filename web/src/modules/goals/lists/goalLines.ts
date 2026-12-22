import type { Goal, GoalAsk, GoalEntry, GoalTrack } from '@/lib/wire';

/**
A person as a list line names them.
*/
export interface Who {
  id: number;
  name: string;
  color: string;
}

/**
The number a list line shows for a goal: the first track, or the reader's own when the goal is tracked by each.
*/
export function trackOf(goal: Goal, personId?: number): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}

/**
Where a goal stands, in words. A goal in money never shows its amount on a list.
*/
export function standingOf(goal: Goal, track: GoalTrack): string {
  return goal.unit.kind === 'money' ? track.standingInWords : track.standing;
}

/**
What is asked, in words. A goal in money never shows its amount on a list.
*/
export function askOf(goal: Goal, ask: GoalAsk): string {
  return goal.unit.kind === 'money' ? ask.textInWords : ask.short;
}

/**
The people a goal belongs to; none for a goal of the whole family.
*/
export function ownersOf(goal: Goal, people: readonly Who[]): readonly Who[] {
  return people.filter((person) => goal.ownerIds.includes(person.id));
}

/**
One thing a goal still asks for.
*/
export interface Ask {
  goal: Goal;
  track: GoalTrack;
  ask: GoalAsk;
}

/**
Every ask still open on the goals that are going, soonest first.
*/
export function openAsks(goals: readonly Goal[]): readonly Ask[] {
  const asks: Ask[] = [];
  for (const goal of goals) {
    if (goal.state !== 'active') continue;
    for (const track of goal.tracks) {
      if (track.ask) asks.push({ goal, track, ask: track.ask });
    }
  }
  return asks.toSorted((a, b) => a.ask.by.localeCompare(b.ask.by));
}

/**
True when an entry has something to say beside its goal's name.
*/
export function hasWords(entry: GoalEntry, goal: Goal | undefined): boolean {
  return (
    entry.note !== '' ||
    (goal !== undefined && goal.unit.kind !== 'money' && goal.unit.kind !== 'none')
  );
}
