import { defineModule } from '@/shared/board';
import { comingWidget } from './widgets';
import { ProjectsAdmin } from './ProjectsAdmin';

/**
A day to get ready for, such as hosting friends, moving a room or a trip: a
board and a list made together from a template. The server half is in
`internal/projects`. Its Admin section reopens what was put away and keeps a
parent's own templates; a project's board, its tiles and New board are the
platform's (`shared/board`).
*/
export const projectsModule = defineModule({
  id: 'projects',
  name: 'Projects',
  widgets: [comingWidget],
  admin: [
    {
      path: 'projects',
      group: 'everyday',
      label: 'Projects',
      about: 'Projects put away and your templates.',
      Component: ProjectsAdmin,
    },
  ],
});
