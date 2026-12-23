import { IconSettings } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { AdminPage } from './AdminPage';

/**
The parents' console.
*/
export const adminModule = defineModule({
  id: 'admin',
  name: 'Admin',
  nav: { to: '/admin', label: 'Admin', icon: IconSettings },
  routes: [{ path: '/admin/*', Component: AdminPage }],
});
