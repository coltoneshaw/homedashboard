import { IconHome } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { HousePage } from './HousePage';

/**
Lights, scenes, speakers and signals.
*/
export const houseModule = defineModule({
  id: 'house',
  name: 'House',
  nav: { to: '/house', label: 'House', icon: IconHome },
  routes: [{ path: '/house', Component: HousePage }],
});
