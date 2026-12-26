import { defineSheet } from '@/shared/board';
import { AddTaskSheetView } from './AddTaskSheet';
import { ADD_TASK_SHEET, TODO_SHEET } from './ids';
import { TodoSheetView } from './TodoSheet';

/**
A person's whole list, full screen, opened with their id.
*/
export const todoSheet = defineSheet({ id: TODO_SHEET, Component: TodoSheetView });

/**
The add-a-to-do box, opened from the dock, or from a person's tile with
their id picked.
*/
export const taskAddSheet = defineSheet({ id: ADD_TASK_SHEET, Component: AddTaskSheetView });
