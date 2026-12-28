import { IconChecklist } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { PersonPage } from './PersonPage';
import { myDayWidget, personWidget, todoWidget, whatsNextWidget } from './widgets';
import { taskAddSheet, todoSheet } from './todo/sheet';
import { ADD_TASK_SHEET } from './todo/ids';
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
  sheets: [todoSheet, logSheet, taskAddSheet],
  adds: [
    {
      id: 'me.todo',
      label: 'To-do',
      icon: IconChecklist,
      sheet: ADD_TASK_SHEET,
      who: 'anyone',
      rank: 10,
    },
  ],
  admin: [
    {
      path: 'tasks',
      group: 'everyday',
      label: 'Tasks',
      about: 'One-off to-dos and who they belong to.',
      Component: TasksAdmin,
    },
  ],
});
