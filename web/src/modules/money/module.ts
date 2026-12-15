import { IconLock } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { moneyMetrics } from './metrics';
import { MoneyPage } from './MoneyPage';
import {
  approvalsWidget,
  budgetWidget,
  checkInWidget,
  decidedWidget,
  sampleBudgetWidget,
  yearSoFarWidget,
} from './widgets';

/**
The month and the money goals, behind the parent PIN.
*/
export const moneyModule = defineModule({
  id: 'money',
  name: 'Money',
  nav: { to: '/money', label: 'Money', icon: IconLock },
  routes: [{ path: '/money', Component: MoneyPage }],
  widgets: [
    budgetWidget,
    approvalsWidget,
    decidedWidget,
    yearSoFarWidget,
    checkInWidget,
    sampleBudgetWidget,
  ],
  metrics: moneyMetrics,
});
