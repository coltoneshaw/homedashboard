import { IconToolsKitchen2 } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { dinnerAddSheet, groceryAddSheet, mealsAdds } from './adds';
import { mealsBoard } from './mealsBoard';
import { MealsPage } from './MealsPage';
import { StockPage } from './StockPage';
import {
  dinnerCardsWidget,
  dinnerSheet,
  groceriesWidget,
  stockWidget,
  tonightWidget,
  weekSheet,
  weekWidget,
} from './widgets';
import { MealsAdmin } from './MealsAdmin';

/**
The week's dinners, groceries and what is in the house.
*/
export const mealsModule = defineModule({
  id: 'meals',
  name: 'Meals',
  nav: { to: '/meals', label: 'Meals', icon: IconToolsKitchen2 },
  routes: [
    { path: '/meals', Component: MealsPage, board: mealsBoard },
    { path: '/stock', Component: StockPage, title: 'What we have', parent: '/meals' },
  ],
  widgets: [tonightWidget, weekWidget, dinnerCardsWidget, groceriesWidget, stockWidget],
  sheets: [dinnerSheet, weekSheet, groceryAddSheet, dinnerAddSheet],
  adds: mealsAdds,
  admin: [
    {
      path: 'meals',
      group: 'everyday',
      label: 'Meals',
      about: 'Recipes, who cooks, and what is in the house.',
      Component: MealsAdmin,
    },
  ],
});
