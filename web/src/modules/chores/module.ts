import { IconCircleCheck } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { ChoresPage } from './ChoresPage';

/**
Jobs, the star bank and what stars buy.
*/
export const choresModule = defineModule({
  id: 'chores',
  name: 'Chores',
  nav: { to: '/chores', label: 'Chores', icon: IconCircleCheck },
  routes: [{ path: '/chores', Component: ChoresPage }],
});
