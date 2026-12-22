import { defineWidget, noSettings } from '@/shared/board';
import { NotePreview, NoteTile } from '../NoteTile';

export const noteWidget = defineWidget({
  id: 'goals.note',
  name: 'Our note',
  sizes: ['2x1'],
  parse: noSettings,
  emptyState: { 'GET /goal-containers': () => ({ containers: [], isMoreForParents: false }) },
  Preview: NotePreview,
  Component: NoteTile,
});
