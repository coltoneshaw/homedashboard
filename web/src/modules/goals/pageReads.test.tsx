import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsHousehold, goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import { goalsModule } from './module';

describe('what the Goals page reads on one load', () => {
  it.each(['parent', 'wall'] as const)(
    'asks once for its series and once for its containers, as the %s',
    async (who) => {
      const stubs = goalsStubs();
      const series = stubs['GET /goal-series'];
      const containers = stubs['GET /goal-containers'];
      if (!series || !containers) throw new Error('goalsStubs lost a read');
      const reads = { series: [] as string[], containers: [] as string[] };
      renderModule(goalsModule, {
        at: '/goals',
        who,
        api: {
          ...stubs,
          'GET /goal-series': (asked) => {
            reads.series.push(asked.query.toString());
            return series(asked);
          },
          'GET /goal-containers': (asked) => {
            reads.containers.push(asked.query.toString());
            return containers(asked);
          },
        },
      });
      expect(await screen.findByRole('heading', { name: 'Goals' })).toBeVisible();
      // Every goal's tile is drawn, so any read a late tile would ask for has gone out.
      for (const goal of goalsHousehold().goals) {
        expect((await screen.findAllByText(goal.title)).length).toBeGreaterThan(0);
      }
      expect(reads.series).toHaveLength(1);
      expect(reads.containers).toEqual(['state=live']);
    },
  );
});
