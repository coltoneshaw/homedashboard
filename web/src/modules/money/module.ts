import { IconWallet } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { moneyMetrics } from './metrics';
import { MoneyAdmin } from './MoneyAdmin';
import { MoneyPage } from './MoneyPage';
import {
  approvalsWidget,
  budgetWidget,
  categoryWidget,
  checkInWidget,
  comingWidget,
  decidedWidget,
  leftWidget,
  potsWidget,
  reviewWidget,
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
  routes: [{ path: '/money', Component: MoneyPage }],
  widgets: [
    budgetWidget,
    leftWidget,
    potsWidget,
    categoryWidget,
    comingWidget,
    reviewWidget,
    yearSoFarWidget,
    approvalsWidget,
    decidedWidget,
    checkInWidget,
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
