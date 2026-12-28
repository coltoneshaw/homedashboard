import { defineModule } from '@/shared/board';
import { TALK_SHEET } from './ids';
import { talkSheet, typeSheet } from './sheet';
import { TalkAdmin } from './TalkAdmin';

/**
Talk: a spoken sentence becomes the groceries and to-dos it names, shown once and
added when the person agrees. The server half is in `internal/voice`. The dock's
Talk button opens the sheet by its id (`voice.talk`); the shell draws the button
only when this module is on.
*/
export const voiceModule = defineModule({
  id: 'voice',
  name: 'Talk',
  sheets: [talkSheet, typeSheet],
  talk: TALK_SHEET,
  admin: [
    {
      path: 'talk',
      group: 'everyday',
      label: 'Talk',
      about: 'Hearing for Talk.',
      Component: TalkAdmin,
    },
  ],
});
