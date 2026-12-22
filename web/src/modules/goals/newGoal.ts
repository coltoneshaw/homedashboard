import type { GoalProgress } from './parts/goalProgress';

interface NewGoal {
  kind: GoalProgress['kind'] | 'money';
  amount: number;
  unit: string;
  per: 'week' | 'month';
}

const weekdays = ['M', 'T', 'W', 'T', 'F', 'S', 'S'];
const months = ['J', 'F', 'M', 'A', 'M', 'J', 'J', 'A', 'S', 'O', 'N', 'D'];

/**
Where a brand new goal starts, from what the form asked for.
*/
export function startingProgress({ kind, amount, unit, per }: NewGoal): GoalProgress {
  switch (kind) {
    case 'number': {
      return { kind, value: 0, target: amount, unit: unit || 'times' };
    }
    case 'money': {
      return { kind: 'number', value: 0, target: 100, unit: 'percent', isPercentOnly: true };
    }
    case 'group': {
      return { kind, parts: [] };
    }
    case 'limit': {
      return { kind, used: 0 };
    }
    case 'rhythm': {
      const labels = per === 'week' ? weekdays : months;
      return {
        kind,
        marks: labels.map((label, index) => ({ label, state: index === 0 ? 'now' : 'open' })),
      };
    }
    case 'time': {
      return {
        kind,
        weeksSince: 0,
        marks: months.map((label, index) => ({ label, state: index === 0 ? 'now' : 'open' })),
      };
    }
    case 'plan': {
      return {
        kind,
        steps: Array.from({ length: amount }, (_, index) => ({
          label: unit ? `${index + 1} ${unit}` : String(index + 1),
          height: index + 1,
          state: index === 0 ? 'now' : 'open',
        })),
      };
    }
    case 'countdown': {
      return { kind, count: amount, unit: 'days', until: `until ${unit || 'the day'}` };
    }
  }
}
