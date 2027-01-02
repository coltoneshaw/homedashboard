import { defineModule } from '@/shared/board';

/**
People: the contacts outside the house the family keeps birthdays and
anniversaries for. The server sends their dates to the calendar and Today;
the module's own screen comes later.
*/
export const contactsModule = defineModule({
  id: 'contacts',
  name: 'People',
});
