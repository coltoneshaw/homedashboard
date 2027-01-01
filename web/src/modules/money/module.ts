import { IconWallet } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { moneyGoalOffers, moneyGoalTemplates } from './goalTemplates';
import { CHECKIN_SHEET } from './checkinNames';
import { WAITING_SHEET } from './LedgerTiles';
import { MoneyAdmin } from './MoneyAdmin';
import { MoneyPage } from './MoneyPage';
import { balance, savingsGoal } from './readyTiles';
import {
  budgetUsedWidget,
  budgetSheet,
  waitingSheet,
  budgetWidget,
  comingWidget,
  daysLeftWidget,
  flowWidget,
  accountsWidget,
  savingsWidget,
  spendCalendarWidget,
  waitingWidget,
  wentWidget,
  checkinSheet,
  checkinWidget,
  kidBuysWidget,
  kidClimbWidget,
  kidDaysWidget,
  kidFamilyWidget,
  kidGoalWidget,
  kidKeptWidget,
  kidLastWidget,
  kidSpendingWidget,
  kidStreakWidget,
  linkedBudgetWidget,
  yearSoFarWidget,
} from './widgets';

/**
The month's budget as shares. Its
page is the parents' own until one of them shows it to someone (Admin,
Visibility): the server leaves it out of everyone else's dock.
*/
export const moneyModule = defineModule({
  id: 'money',
  name: 'Money',
  nav: { to: '/money', label: 'Money', icon: IconWallet },
  routes: [{ path: '/money', Component: MoneyPage }],
  noticeSheets: { 'money.waiting': WAITING_SHEET, 'money.checkin': CHECKIN_SHEET },
  widgets: [
    budgetUsedWidget,
    daysLeftWidget,
    budgetWidget,
    spendCalendarWidget,
    wentWidget,
    accountsWidget,
    savingsWidget,
    flowWidget,
    waitingWidget,
    checkinWidget,
    comingWidget,
    yearSoFarWidget,
    linkedBudgetWidget,
    kidGoalWidget,
    kidSpendingWidget,
    kidStreakWidget,
    kidDaysWidget,
    kidClimbWidget,
    kidKeptWidget,
    kidFamilyWidget,
    kidBuysWidget,
    kidLastWidget,
  ],
  sheets: [budgetSheet, waitingSheet, checkinSheet],
  readyTiles: [savingsGoal, balance],
  goalOffers: moneyGoalOffers,
  goalTemplates: moneyGoalTemplates,
  admin: [
    {
      path: 'money',
      group: 'goals',
      label: 'Money',
      about: 'Which categories are spending money and which build up, like a sinking fund.',
      Component: MoneyAdmin,
    },
  ],
});
