import { defineModule } from '@/shared/board';

/**
Reading a sentence aloud through the wall's speakers. The server half is in
`internal/speech`: the page asks it for the audio and plays it. It has no page
and no tile of its own; the Read control belongs to the tiles that show a
sentence.
*/
export const speechModule = defineModule({
  id: 'speech',
  name: 'Read to me',
});
