import { describe, expect, it } from 'vitest';
import { stubApi } from '@/test/renderUi';
import { moneyBudget, moneyCategory } from '@/test/wireFixtures';
import { moneyMetrics } from './metrics';

/**
What Money publishes when its server sends this budget.
*/
async function published(budget = moneyBudget()) {
  stubApi({ 'GET /money/budget': () => budget });
  return moneyMetrics.read();
}

describe('moneyMetrics', () => {
  it('reads a pot as how far along it is', async () => {
    const [pot] = await published(
      moneyBudget({
        categories: [moneyCategory({ name: 'Summer camp', kind: 'pot', percent: 42 })],
      }),
    );
    expect(pot).toMatchObject({
      id: 'money.category.c-groceries',
      name: 'Summer camp',
      group: 'Money',
      kind: 'pot',
      reading: { percent: 42, big: '42%', small: 'of the way' },
    });
  });

  it('reads a limit against how much of the month has gone', async () => {
    const [groceries, eating] = await published(
      moneyBudget({
        gone: 45,
        categories: [
          moneyCategory({ percent: 52 }),
          moneyCategory({ id: 'money.category.c-eating', name: 'Eating out', percent: 132 }),
        ],
      }),
    );
    expect(groceries).toMatchObject({
      name: 'Groceries budget',
      group: 'Money',
      kind: 'limit',
      reading: {
        percent: 52,
        big: '52%',
        small: 'of the limit used',
        status: { tone: 'attention' },
      },
    });
    expect(eating).toMatchObject({
      kind: 'limit',
      reading: { percent: 100, small: 'Limit reached', status: { tone: 'urgent' } },
    });
  });
});
