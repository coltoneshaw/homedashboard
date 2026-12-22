import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import {
  GOAL_SHEET,
  GOAL_TILE,
  goalPlacement,
  goalSizes,
  KEPT_TILE,
  YEAR_TILE,
} from './goalsBoard';
import { GoalSheetView } from './GoalSheetView';
import { useGoals } from './goalsStore';
import { GoalTile } from './GoalTile';
import { KeptTile } from './KeptTile';
import { MoneyGoalsTile } from './MoneyGoalsTile';
import { MyGoalsTile } from './MyGoalsTile';
import { YearTile } from './YearTile';

/**
What the budget answers when it has nothing: a goal that follows a limit asks for it.
*/
const noBudget = {
  'GET /money/budget': () => ({
    month: '2026-12-01',
    day: 1,
    days: 31,
    gone: 3,
    categories: [],
    groups: [],
    spending: [],
    savings: [],
    went: [],
    goals: [],
    biggestDays: [],
  }),
};

function parseGoal(raw: unknown): { goalId: string } {
  return {
    goalId:
      typeof raw === 'object' && raw !== null && 'goalId' in raw && typeof raw.goalId === 'string'
        ? raw.goalId
        : '',
  };
}

/**
Every goal the wall may show, as something a parent can put on a board.
*/
function useGoalChoices() {
  return useGoals()
    .goals.filter((goal) => goal.isParentsOnly !== true)
    .map((goal) => {
      const { id, size, settings } = goalPlacement(goal);
      return { id, label: goal.title, size, settings };
    });
}

export const goalWidget = defineWidget({
  id: GOAL_TILE,
  name: 'A goal',
  sizes: goalSizes,
  parse: parseGoal,
  useChoices: useGoalChoices,
  emptyState: noBudget,
  Component: GoalTile,
});

export const yearWidget = defineWidget({
  id: YEAR_TILE,
  name: 'Our word for the year',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: YearTile,
});

export const keptWidget = defineWidget({
  id: KEPT_TILE,
  name: 'Goals behind the PIN',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  emptyState: noBudget,
  Component: KeptTile,
});

export const myGoalsWidget = defineWidget({
  id: 'goals.mine',
  name: 'My goals',
  sizes: ['2x3', '3x3', '2x2', '1x3'],
  isPersonal: true,
  parse: noSettings,
  emptyState: noBudget,
  Component: MyGoalsTile,
});

export const moneyGoalsWidget = defineWidget({
  id: 'goals.money',
  isSample: true,
  name: 'Money goals',
  sizes: ['2x2', '2x1', '1x2', '2x3'],
  // The money goals are the parents': offered only on a board behind the PIN.
  isParentsOnly: true,
  parse: noSettings,
  emptyState: noBudget,
  Component: MoneyGoalsTile,
});

export const goalSheet = defineSheet({ id: GOAL_SHEET, Component: GoalSheetView });
