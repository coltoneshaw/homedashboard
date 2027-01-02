import { defineWidget } from '@/shared/board';
import { parseComing } from './coming';
import { ComingPreview, ComingTile } from './ComingTile';

/**
Who is coming to a project. The guest dialog places it on the project's board
(settings {boardKey}); it is left out of the gallery, since it follows one project.
*/
export const comingWidget = defineWidget({
  id: 'projects.coming',
  name: 'Coming',
  sizes: ['2x1'],
  isPlacedByModule: true,
  parse: parseComing,
  Preview: ComingPreview,
  Component: ComingTile,
  // What the server sends when there are no projects.
  emptyState: { 'GET /projects': () => ({ projects: [] }) },
});
