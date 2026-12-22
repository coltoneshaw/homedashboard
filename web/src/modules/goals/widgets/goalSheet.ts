import { defineSheet } from '@/shared/board';
import { GOAL_SHEET } from '../goalsBoard';
import { GoalSheetView } from '../GoalSheetView';

export const goalSheet = defineSheet({ id: GOAL_SHEET, Component: GoalSheetView });
