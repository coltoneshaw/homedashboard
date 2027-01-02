import { IconAddressBook } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { PeoplePage } from './PeoplePage';

/**
The people in our lives beyond the house and the dates that matter to them.
The server half is in `internal/people`.
*/
export const peopleModule = defineModule({
  id: 'people',
  name: 'People',
  nav: { to: '/people', label: 'People', icon: IconAddressBook },
  routes: [{ path: '/people', Component: PeoplePage }],
});
