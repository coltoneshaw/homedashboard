import { describe, expect, it } from 'vitest';
import { moneyGoalOffers, moneyGoalTemplates } from './goalTemplates';

describe("Money's goal offers and templates", () => {
  it('offers the two things the server offers, named after Money', () => {
    expect(moneyGoalOffers.map((offer) => offer.type)).toEqual(['money.balance', 'money.spending']);
  });

  it.each([
    { id: 'money.save-up', type: 'money.balance', frame: 'by_date' },
    { id: 'money.pay-down', type: 'money.balance', frame: 'by_date', target: 0 },
    { id: 'money.weekly-limit', type: 'money.spending', frame: 'repeating', period: 'week' },
    { id: 'money.monthly-limit', type: 'money.spending', frame: 'repeating', period: 'month' },
  ])('makes $id a goal of $type', ({ id, type, frame, period, target }) => {
    const template = moneyGoalTemplates.find((each) => each.id === id);
    expect(template?.type).toBe(type);
    expect(template?.form.frame).toBe(frame);
    expect(template?.form.period).toBe(period);
    expect(template?.form.targetMilli).toBe(target);
  });

  it('knows no account, no category and no title: a template cannot name a pot or widen who sees it', () => {
    for (const template of moneyGoalTemplates) {
      expect(template.form.picked).toBeUndefined();
      expect(template.form.title).toBeUndefined();
    }
  });

  it('keeps the budget tile to the monthly limit alone', () => {
    const withBudget = moneyGoalTemplates.filter((each) =>
      each.board.some((tile) => tile.widget === 'money.budget'),
    );
    expect(withBudget.map((each) => each.id)).toEqual(['money.monthly-limit']);
  });
});
