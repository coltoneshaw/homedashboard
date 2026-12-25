import { defineSheet } from '@/shared/board';
import { TALK_SHEET, TYPE_SHEET } from './ids';
import { MicSheetView } from './MicSheet';
import { TalkSheetView } from './TalkSheet';

/**
Talk, a dialog over the wall: the microphone listens to one sentence, shows what it makes, one confirm.
*/
export const talkSheet = defineSheet({ id: TALK_SHEET, Component: MicSheetView });

/**
The typed box, off the dock.
*/
export const typeSheet = defineSheet({ id: TYPE_SHEET, Component: TalkSheetView });
