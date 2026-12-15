import { defineWidget, noSettings } from '@/shared/board';
import {
  ApprovalsTile,
  BudgetTile,
  CheckInTile,
  DecidedTile,
  SampleBudgetTile,
  YearSoFarTile,
} from './MoneyTiles';

// Every Money widget is for the parents: it is only offered on a board that
// is itself behind the parent PIN.

export const budgetWidget = defineWidget({
  id: 'money.budget',
  name: "This month's budget",
  sizes: ['2x2', '2x3', '3x2', '1x3'],
  isParentsOnly: true,
  parse: noSettings,
  Component: BudgetTile,
});

export const yearSoFarWidget = defineWidget({
  id: 'money.year',
  name: 'How the year is going',
  sizes: ['2x1', '3x1', '1x1'],
  isParentsOnly: true,
  parse: noSettings,
  Component: YearSoFarTile,
});

export const approvalsWidget = defineWidget({
  id: 'money.approvals',
  name: 'Waiting for a yes',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: ApprovalsTile,
});

export const decidedWidget = defineWidget({
  id: 'money.decided',
  name: 'Decided',
  sizes: ['2x1', '2x2', '1x2'],
  isParentsOnly: true,
  parse: noSettings,
  Component: DecidedTile,
});

export const checkInWidget = defineWidget({
  id: 'money.checkin',
  name: 'Monthly check-in',
  sizes: ['2x1', '1x1', '3x1'],
  isParentsOnly: true,
  parse: noSettings,
  Component: CheckInTile,
});

export const sampleBudgetWidget = defineWidget({
  id: 'money.notice',
  name: 'Sample content notice',
  sizes: ['2x1', '1x1', '3x1'],
  isParentsOnly: true,
  parse: noSettings,
  Component: SampleBudgetTile,
});
