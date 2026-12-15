import { defineModule } from '@/shared/board';
import { PersonPage } from './PersonPage';
import { useTodosLeft } from './todosStore';
import { myDayWidget, personWidget, quickTodosWidget, whatsNextWidget } from './widgets';
import { TasksAdmin } from './TasksAdmin';

/**
Each person's own dashboard, reached from their face in the dock, and their
card for any board.
*/
export const meModule = defineModule({
  id: 'me',
  name: 'People',
  routes: [{ path: '/me/:personId', Component: PersonPage }],
  widgets: [personWidget, myDayWidget, whatsNextWidget, quickTodosWidget],
  useAttention: useTodosLeft,
  admin: [
    {
      path: 'tasks',
      label: 'Tasks',
      about: 'One-off to-dos and who they belong to.',
      Component: TasksAdmin,
    },
  ],
});
