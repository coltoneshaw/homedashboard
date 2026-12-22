import { defineModule } from '@/shared/board';

/**
The photos the wall shows when nobody is touching it. The server half is in
`internal/idle`; the idle screen itself is built on top of this.
*/
export const idleModule = defineModule({
  id: 'idle',
  name: 'Idle photos',
});
