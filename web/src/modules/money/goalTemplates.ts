import { IconBuildingBank, IconReceipt } from '@tabler/icons-react';
import { defineGoalOffer, defineGoalTemplate } from '@/shared/board';

/**
What Money offers as goals, on the screen. The offers themselves are the
server's: an account's balance, and what went out of some categories. Both
are the parents' alone, and no template below changes that: a template knows
no account and no category, so it prefills neither.
*/
export const moneyGoalOffers = [
  defineGoalOffer({ type: 'money.balance', icon: IconBuildingBank }),
  defineGoalOffer({ type: 'money.spending', icon: IconReceipt }),
];

/**
Four ready-made goals that follow the budget. Each names the goal tiles it
starts with by id, and the budget tile on the monthly limit's board.
*/
export const moneyGoalTemplates = [
  defineGoalTemplate({
    id: 'money.save-up',
    name: 'Save for something',
    blurb: 'Watch an account grow toward a trip or a repair.',
    type: 'money.balance',
    form: { frame: 'by_date' },
    board: [
      { widget: 'goals.goal', size: '2x2' },
      { widget: 'goals.pace', size: '2x1' },
      { widget: 'goals.history', size: '2x2' },
      {
        widget: 'basics.note',
        size: '2x1',
        settings: { title: 'What it is for', words: '', emphasis: 'normal' },
      },
    ],
  }),
  defineGoalTemplate({
    id: 'money.pay-down',
    name: 'Pay something off',
    blurb: 'Watch what is owed shrink to nothing.',
    type: 'money.balance',
    form: { frame: 'by_date', targetMilli: 0 },
    board: [
      { widget: 'goals.goal', size: '2x2' },
      { widget: 'goals.pace', size: '2x1' },
      { widget: 'goals.history', size: '2x2' },
    ],
  }),
  defineGoalTemplate({
    id: 'money.weekly-limit',
    name: 'A weekly spending limit',
    blurb: 'Keep groceries under a limit each week.',
    type: 'money.spending',
    form: { frame: 'repeating', period: 'week' },
    board: [
      { widget: 'goals.goal', size: '2x2' },
      { widget: 'goals.record', size: '2x1' },
      { widget: 'goals.history', size: '2x2' },
    ],
  }),
  defineGoalTemplate({
    id: 'money.monthly-limit',
    name: 'A monthly spending limit',
    blurb: 'Keep eating out under a limit each month.',
    type: 'money.spending',
    form: { frame: 'repeating', period: 'month' },
    board: [
      { widget: 'goals.goal', size: '2x2' },
      { widget: 'goals.record', size: '2x1' },
      { widget: 'goals.history', size: '2x2' },
      { widget: 'money.budget', size: '2x2' },
    ],
  }),
];
