import { defineWidget, noSettings } from '@/shared/board';
import { MyStarsTile } from './MyStarsTile';

export const myStarsWidget = defineWidget({
  id: 'chores.stars',
  name: 'My stars',
  sizes: ['2x1', '1x1'],
  isPersonal: true,
  parse: noSettings,
  Component: MyStarsTile,
});
