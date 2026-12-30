import { defineWidget, tileRead } from '@/shared/board';
import { ListSettingsPanel } from './ListSettingsPanel';
import { parseList } from './listSettings';
import { ListTile } from './ListTile';
import { listQuery } from './useLists';

export const listWidget = defineWidget({
  id: 'lists.list',
  name: 'A list',
  sizes: ['2x3', '2x2', '3x2', '4x2', '6x2'],
  isRepeatable: true,
  parse: parseList,
  Settings: ListSettingsPanel,
  reads: (settings) => (settings.listId === 0 ? [] : [tileRead(listQuery(settings.listId))]),
  Component: ListTile,
});
