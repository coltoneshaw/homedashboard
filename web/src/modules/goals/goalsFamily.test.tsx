import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { goalList } from '@/test/wireFixtures';
import { goalsModule } from './module';

describe("one person's goals and the family", () => {
  it('says the family could not be loaded, and asks for no goals', async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals/3',
      api: {
        ...goalsStubs(),
        'GET /people': () => refuse(500, 'internal error'),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByText('Could not load the family')).toBeVisible();
    // Never everyone's goals in place of one person's.
    expect(asked).toEqual([]);
  });
});
