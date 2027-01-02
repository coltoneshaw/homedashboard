import { IconAddressBook } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { PeoplePage } from './PeoplePage';
import { PersonPage } from './PersonPage';

/**
People: the contacts outside the house the family keeps birthdays and
anniversaries for. The server sends their dates to the calendar and Today;
this is the screen that lists them, and where a parent adds and edits.
*/
export const contactsModule = defineModule({
  id: 'contacts',
  name: 'People',
  nav: { to: '/people', label: 'People', icon: IconAddressBook, isMore: true },
  routes: [
    { path: '/people', Component: PeoplePage },
    { path: '/people/:id', Component: PersonPage, title: 'Person', parent: '/people' },
  ],
});
