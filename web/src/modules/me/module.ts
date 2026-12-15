import { defineModule } from '@/shared/board';
import { PersonPage } from './PersonPage';

/**
Each person's own dashboard, reached from their face in the dock.
*/
export const meModule = defineModule({
  id: 'me',
  name: 'People',
  routes: [{ path: '/me/:personId', Component: PersonPage }],
});
