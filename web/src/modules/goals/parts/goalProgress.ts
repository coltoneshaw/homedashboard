/**
What a goal's progress is and how to say it in words, for everything that shows a goal.
*/

/**
How a goal is going on the sample screens: on track, needs a push, behind or done.
*/
export type GoalStatusName = 'on-track' | 'push' | 'behind' | 'done';

/**
How far a goal has come, by the kind of goal it is. Every goal is one of
these, and everything that shows a goal works from this alone.
*/
export type GoalProgress =
  | {
      /**
      Reach a number: 12 of 20 books.
      */
      kind: 'number';
      value: number;
      target: number;
      /**
      What is counted: "books".
      */
      unit: string;
      /**
      Show only how far along, never the numbers. For money.
      */
      isPercentOnly?: boolean;
      /**
      Where on pace would be today, 0 to 100.
      */
      pace?: number;
    }
  | {
      /**
      Stay under a limit. `used` is 0 to 100 of the limit.
      */
      kind: 'limit';
      used: number;
      pace?: number;
    }
  | {
      /**
      Keep a rhythm: a box per week or month.
      */
      kind: 'rhythm';
      marks: readonly { label: string; state: 'done' | 'missed' | 'now' | 'open' }[];
    }
  | {
      /**
      Make time for something: a box per month it happened, and how long since the last one.
      */
      kind: 'time';
      marks: readonly { label: string; state: 'done' | 'missed' | 'now' | 'open' }[];
      weeksSince: number;
      /**
      When the next one is, in words: "Saturday". Left out when nothing is planned.
      */
      planned?: string;
    }
  | {
      /**
      Follow a plan: steps that climb to a finish.
      */
      kind: 'plan';
      steps: readonly { label: string; height: number; state: 'done' | 'now' | 'open' }[];
    }
  | {
      /**
      An overarching goal: it has no number of its own, only the goals grouped under it.
      */
      kind: 'group';
      parts: readonly { id: string; title: string; status: GoalStatusName; percent?: number }[];
    }
  | {
      /**
      Look forward to something.
      */
      kind: 'countdown';
      count: number;
      unit: string;
      until: string;
    };

/**
One line of where a goal stands, in words. Never an amount of money.
*/
export function goalStanding(progress: GoalProgress): string {
  switch (progress.kind) {
    case 'number': {
      return progress.isPercentOnly
        ? `${Math.round((progress.value / progress.target) * 100)}% of the way`
        : `${progress.value} of ${progress.target} ${progress.unit}`;
    }
    case 'limit': {
      return progress.used >= 100 ? 'Limit reached' : `${progress.used}% of the limit used`;
    }
    case 'rhythm': {
      const done = progress.marks.filter((mark) => mark.state === 'done').length;
      const past = progress.marks.filter((mark) => mark.state !== 'open').length;
      return `${done} of ${past} so far`;
    }
    case 'time': {
      if (progress.planned) return `Next one ${progress.planned}`;
      if (progress.weeksSince === 0) return 'Had one this week';
      return progress.weeksSince === 1
        ? '1 week since the last one'
        : `${progress.weeksSince} weeks since the last one`;
    }
    case 'plan': {
      const at = progress.steps.findIndex((step) => step.state === 'now');
      const now = progress.steps[at];
      return now
        ? `Step ${at + 1} of ${progress.steps.length} · ${now.label}`
        : `All ${progress.steps.length} steps done`;
    }
    case 'group': {
      const fine = progress.parts.filter(
        (part) => part.status === 'on-track' || part.status === 'done',
      ).length;
      return progress.parts.length === 0
        ? 'Nothing under it yet'
        : `${fine} of ${progress.parts.length} on track`;
    }
    case 'countdown': {
      return `${progress.count} ${progress.unit} ${progress.until}`;
    }
  }
}

/**
How far along a goal is, 0 to 100. Nothing for a goal that only counts down.
*/
export function goalPercent(progress: GoalProgress): number | undefined {
  switch (progress.kind) {
    case 'number': {
      return Math.round((progress.value / progress.target) * 100);
    }
    case 'limit': {
      return Math.min(progress.used, 100);
    }
    case 'rhythm':
    case 'time': {
      const past = progress.marks.filter((mark) => mark.state !== 'open' && mark.state !== 'now');
      return past.length === 0
        ? 0
        : Math.round((past.filter((mark) => mark.state === 'done').length / past.length) * 100);
    }
    case 'plan': {
      const done = progress.steps.filter((step) => step.state === 'done').length;
      return Math.round((done / progress.steps.length) * 100);
    }
    case 'group': {
      const known = progress.parts
        .map((part) => part.percent)
        .filter((percent): percent is number => percent !== undefined);
      return known.length === 0
        ? undefined
        : Math.round(known.reduce((sum, percent) => sum + percent, 0) / known.length);
    }
    case 'countdown': {
      return undefined;
    }
  }
}

/**
How a goal compares with where it should be today, in words. Nothing when it has no pace.
*/
export function goalPace(progress: GoalProgress): string | undefined {
  if (progress.kind === 'number' && progress.pace !== undefined) {
    const gap = Math.round((progress.value / progress.target) * 100) - progress.pace;
    if (gap === 0) return 'Right on pace';
    return gap > 0 ? `${gap}% ahead of pace` : `${-gap}% behind pace`;
  }
  if (progress.kind === 'limit' && progress.pace !== undefined) {
    if (progress.used >= 100) return 'Nothing left this month';
    return progress.used > progress.pace ? 'Going faster than the month' : 'Room left';
  }
  return undefined;
}

/**
The ways a goal can be drawn. Each kind of goal offers a few of them.
*/
export type GoalDisplay =
  | 'boxes'
  | 'bar'
  | 'ring'
  | 'trend'
  | 'number'
  | 'marks'
  | 'ladder'
  | 'list';

/**
What each way of drawing a goal is called on a settings control.
*/
export const displayLabels: Readonly<Record<GoalDisplay, string>> = {
  boxes: 'Boxes',
  bar: 'Bar',
  ring: 'Ring',
  trend: 'Chart',
  number: 'Big number',
  marks: 'Boxes',
  ladder: 'Steps',
  list: 'List',
};

/**
More boxes than this and a number goal is better drawn as a bar.
*/
const MOST_BOXES = 24;

/**
The ways this goal can be drawn, the usual one first. A chart over time is
offered only when there is a history to chart.
*/
export function displaysFor(progress: GoalProgress, hasHistory = false): readonly GoalDisplay[] {
  const trend: readonly GoalDisplay[] = hasHistory ? ['trend'] : [];
  switch (progress.kind) {
    case 'number': {
      return progress.isPercentOnly || progress.target > MOST_BOXES
        ? ['bar', 'ring', ...trend, 'number']
        : ['boxes', 'bar', 'ring', ...trend, 'number'];
    }
    case 'limit': {
      return ['bar', 'ring', ...trend, 'number'];
    }
    case 'rhythm':
    case 'time': {
      return ['marks', 'ring', 'number'];
    }
    case 'plan': {
      return ['ladder', 'bar', 'ring'];
    }
    case 'group': {
      return ['list', 'ring'];
    }
    case 'countdown': {
      return ['number'];
    }
  }
}
