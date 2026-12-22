import { defineWidget, noSettings } from '@/shared/board';
import { MyStarsTile, MyStarsPreview } from './MyStarsTile';
import { noChores } from './noChores';

export const myStarsWidget = defineWidget({
  id: 'chores.stars',
  name: 'My stars',
  sizes: ['1x1', '2x1'],
  isPersonal: true,
  parse: noSettings,
  emptyState: noChores,
  Preview: MyStarsPreview,
  Component: MyStarsTile,
});
