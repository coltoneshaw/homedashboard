import { defineModule } from '@/shared/board';
import { DesignPage } from './DesignPage';

/**
The design system page: every part with how to use it.
*/
export const designModule = defineModule({
  id: 'design',
  name: 'Design system',
  routes: [{ path: '/design', Component: DesignPage }],
});
