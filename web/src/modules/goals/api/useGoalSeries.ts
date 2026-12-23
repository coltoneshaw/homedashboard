import { useQuery } from '@tanstack/react-query';
import { api, ApiError } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import type { GoalDetail } from '@/lib/wire';
import { goalKeys } from './goalKeys';

export type GoalSpan = NonNullable<NonNullable<Routes['GET /goal-series/{id}']['query']>['span']>;

/**
The most series one read asks for: the server takes up to 50.
*/
const MOST = 50;

interface Ask {
  id: number;
  resolve: (goal: GoalDetail) => void;
  reject: (error: unknown) => void;
}

/**
The series asked for since the last read went out, by span.
*/
const waiting = new Map<GoalSpan, Ask[]>();

/**
Sends one read for every series asked for in the same moment and answers
each ask. A series the answer leaves out is one this reader may not see, or
one that is gone: it fails as the single read did, not found.
*/
async function send(span: GoalSpan) {
  const asks = waiting.get(span) ?? [];
  waiting.delete(span);
  const ids = [...new Set(asks.map((ask) => ask.id))];
  for (let start = 0; start < ids.length; start += MOST) {
    const part = ids.slice(start, start + MOST);
    const mine = asks.filter((ask) => part.includes(ask.id));
    try {
      const answer = await api('GET /goal-series', { query: { ids: part.join(','), span } });
      const byId = new Map(answer.goals.map((goal) => [goal.seriesId, goal]));
      for (const ask of mine) {
        const goal = byId.get(ask.id);
        if (goal) ask.resolve(goal);
        else ask.reject(new ApiError(404, 'Not found'));
      }
    } catch (error) {
      for (const ask of mine) ask.reject(error);
    }
  }
}

/**
One series, read together with every other series asked for in the same
moment: a board of goal tiles is one request, not one a tile.
*/
function askSeries(id: number, span: GoalSpan): Promise<GoalDetail> {
  return new Promise((resolve, reject) => {
    const asks = waiting.get(span);
    if (asks) {
      asks.push({ id, resolve, reject });
      return;
    }
    waiting.set(span, [{ id, resolve, reject }]);
    setTimeout(() => {
      void send(span);
    }, 0);
  });
}

/**
One goal read as its series: the tracks over a span (`period`, `year` or `all`).
Each series keeps a key of its own, so a write that tells `goals` refetches
them all, and those refetches go out as one read too.
*/
export function useGoalSeries(id: number | undefined, span: GoalSpan = 'period') {
  return useQuery({
    queryKey: goalKeys.sub('series', { id: id ?? 0, span }),
    queryFn: () => askSeries(id ?? 0, span),
    enabled: id !== undefined,
  });
}
