import { defineModule } from '@/shared/board';

/**
A day to get ready for, such as hosting friends, moving a room or a trip: a
board and a list made together from a template. The server half is in
`internal/projects`. Bare for now: its pages, tiles and sheets come next.
*/
export const projectsModule = defineModule({
  id: 'projects',
  name: 'Projects',
});
