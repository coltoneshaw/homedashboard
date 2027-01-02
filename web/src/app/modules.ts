import { adminModule } from '@/modules/admin/module';
import { basicsModule } from '@/modules/basics/module';
import { calendarModule } from '@/modules/calendar/module';
import { choresModule } from '@/modules/chores/module';
import { designModule } from '@/modules/design/module';
import { fitnessModule } from '@/modules/fitness/module';
import { goalsModule } from '@/modules/goals/module';
import { houseModule } from '@/modules/house/module';
import { idleModule } from '@/modules/idle/module';
import { listsModule } from '@/modules/lists/module';
import { meModule } from '@/modules/me/module';
import { mealsModule } from '@/modules/meals/module';
import { moneyModule } from '@/modules/money/module';
import { moviesModule } from '@/modules/movies/module';
import { peopleModule } from '@/modules/people/module';
import { projectsModule } from '@/modules/projects/module';
import { contactsModule } from '@/modules/contacts/module';
import { speechModule } from '@/modules/speech/module';
import { voiceModule } from '@/modules/voice/module';
import { todayModule } from '@/modules/today/module';
import type { Module } from '@/shared/board';

/**
Every module in the dashboard, in dock order. This is the one list: the
routes, the dock, the widgets a board can hold and the sheets that can open
are all read from it. Adding a module is one line here.
*/
export const modules: readonly Module[] = [
  todayModule,
  calendarModule,
  choresModule,
  mealsModule,
  listsModule,
  goalsModule,
  fitnessModule,
  houseModule,
  moviesModule,
  moneyModule,
  meModule,
  basicsModule,
  idleModule,
  speechModule,
  voiceModule,
  peopleModule,
  projectsModule,
  contactsModule,
  // A dev build only: a release build has no design gallery, route or code,
  // and the bundler drops the import with the constant condition.
  ...(import.meta.env.DEV ? [designModule] : []),
  adminModule,
];
