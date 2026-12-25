import { defineModule } from '@/shared/board';

/**
Talk: a typed sentence becomes the groceries and to-dos it names, shown once and
added when the person agrees. The server half is in `internal/voice`. The dock's
Talk button and the sheet that shows what was placed come in the next change;
until then the module has no screen and the button stays hidden.
*/
export const voiceModule = defineModule({
  id: 'voice',
  name: 'Talk',
});
