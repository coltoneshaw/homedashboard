import { IconWallet } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { moneyMetrics } from './metrics';
import { MoneyAdmin } from './MoneyAdmin';
import { KidMoneyPage } from './KidMoneyPage';
import { MoneyPage } from './MoneyPage';
import {
  approvalsWidget,
  budgetWidget,
  checkInWidget,
  decidedWidget,
  kidBuysWidget,
  kidClimbWidget,
  kidDaysWidget,
  kidFamilyWidget,
  kidGoalWidget,
  kidKeptWidget,
  kidLastWidget,
  kidSpendingWidget,
  kidStreakWidget,
  yearSoFarWidget,
} from './widgets';

/**
The month's budget, the money goals and what the family asked to buy. Its
page is the parents' own until one of them shows it to someone (Admin,
Visibility): the server leaves it out of everyone else's dock.
*/
export const moneyModule = defineModule({
  id: 'money',
  name: 'Money',
  nav: { to: '/money', label: 'Money', icon: IconWallet },
  routes: [
    { path: '/money', Component: MoneyPage },
    { path: '/money/kid/:personId', Component: KidMoneyPage },
  ],
  widgets: [
    budgetWidget,
    approvalsWidget,
    decidedWidget,
    yearSoFarWidget,
    checkInWidget,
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
  metrics: moneyMetrics,
  admin: [
    {
      path: 'money',
      label: 'Money',
      about: 'Which categories are spending money and which build up, like a sinking fund.',
      Component: MoneyAdmin,
    },
  ],
});
