import { defineModule } from '@/shared/board';
import { AdminPage } from './AdminPage';

/**
The parents' console.
*/
export const adminModule = defineModule({
  id: 'admin',
  name: 'Admin',
  routes: [{ path: '/admin/*', Component: AdminPage }],
});
