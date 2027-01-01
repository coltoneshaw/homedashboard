import { defineWidget, fieldSettings, tileRead } from '@/shared/board';
import type { ListSettings } from './listSettings';
import { ListPreview } from './ListPreview';
import { ListTile } from './ListTile';
import { listQuery } from './useLists';

export const listWidget = defineWidget({
  id: 'lists.list',
  name: 'A list',
  sizes: ['2x3', '2x2', '3x2', '3x3', '4x2', '6x2', '4x3', '6x3'],
  isRepeatable: true,
  ...fieldSettings<ListSettings>({
    defaults: { listId: 0 },
    fields: [{ kind: 'list', key: 'listId', label: 'List' }],
  }),
  reads: (settings) => (settings.listId === 0 ? [] : [tileRead(listQuery(settings.listId))]),
  Component: ListTile,
  preview: { listId: 0 },
  Preview: ListPreview,
});
