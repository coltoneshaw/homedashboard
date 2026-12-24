import { defineModule } from '@/shared/board';
import { PersonPage } from './PersonPage';
import { myDayWidget, personWidget, todoWidget, whatsNextWidget } from './widgets';
import { todoSheet } from './todo/sheet';
import { logSheet } from './log/sheet';
import { TasksAdmin } from './TasksAdmin';

/**
Each person's own dashboard, reached from their face in the dock, and their
card for any board.
*/
export const meModule = defineModule({
  id: 'me',
  name: 'People',
  routes: [{ path: '/me/:personId', Component: PersonPage }],
  widgets: [personWidget, myDayWidget, whatsNextWidget, todoWidget],
  sheets: [todoSheet, logSheet],
  admin: [
    {
      path: 'tasks',
      label: 'Tasks',
      about: 'One-off to-dos and who they belong to.',
      Component: TasksAdmin,
    },
  ],
});
