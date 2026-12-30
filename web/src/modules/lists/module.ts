import { defineModule } from '@/shared/board';
import { ListPage } from './ListPage';
import { listWidget } from './widgets';

/**
The lists a parent makes: each a tile on any board, its own page, and a pop-out
of every row. Groceries is the Meals module's own list.
*/
export const listsModule = defineModule({
  id: 'lists',
  name: 'Lists',
  routes: [{ path: '/lists/:id', Component: ListPage }],
  widgets: [listWidget],
});
