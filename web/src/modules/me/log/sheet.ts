import { defineSheet } from '@/shared/board';
import { LOG_SHEET } from './ids';
import { LogSheetView } from './LogSheet';

/**
What happened for a person, full screen, opened with their id.
*/
export const logSheet = defineSheet({ id: LOG_SHEET, Component: LogSheetView });
