import { defineSheet } from '@/shared/board';
import { TALK_SHEET } from './ids';
import { TalkSheetView } from './TalkSheet';

/**
Talk, a dialog over the wall: what was typed, what it makes, one confirm.
*/
export const talkSheet = defineSheet({ id: TALK_SHEET, Component: TalkSheetView });
