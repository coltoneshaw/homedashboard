import type { GoalDetail } from '@/lib/wire';
import type { Stubs } from './stubApi';

type OneSeries = GoalDetail | Response;

/**
What the server answers for one series, asked as `GET /goal-series/{id}`
would be: handed the id in `path`.
*/
type PerSeries = (asked: {
  path: Readonly<Record<string, string>>;
}) => OneSeries | Promise<OneSeries>;

/**
Answers the batched read (`GET /goal-series?ids=...`) one series at a time,
in the order asked, each goal under the series id it was asked for. A
refusal for any one is the answer for the whole read, as a failed request is.

    stubApi({ ...goalsStubs(), ...eachSeries(() => detail) });
*/
export function eachSeries(answer: PerSeries): Stubs {
  return {
    'GET /goal-series': async ({ query }) => {
      const goals: GoalDetail[] = [];
      const ids = (query.get('ids') ?? '').split(',');
      for (const id of ids) {
        const one = await answer({ path: { id } });
        if (one instanceof Response) return one;
        goals.push({ ...one, seriesId: Number(id) });
      }
      return { goals, isMoreForParents: false };
    },
  };
}
