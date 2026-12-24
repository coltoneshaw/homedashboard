import { defineSheet } from '@/shared/board';
import { TODO_SHEET } from './ids';
import { TodoSheetView } from './TodoSheet';

/**
A person's whole list, full screen, opened with their id.
*/
export const todoSheet = defineSheet({ id: TODO_SHEET, Component: TodoSheetView });
