import { IconShoppingCart, IconToolsKitchen2 } from '@tabler/icons-react';
import { defineSheet } from '@/shared/board';
import type { AddAction } from '@/shared/board';
import { DinnerAddSheet, GroceryAddSheet } from './MealsAddSheets';

/**
The dock's Add for meals: a grocery item, and tonight's dinner.
*/
export const groceryAddSheet = defineSheet({ id: 'meals.addGrocery', Component: GroceryAddSheet });
export const dinnerAddSheet = defineSheet({ id: 'meals.addDinner', Component: DinnerAddSheet });

export const mealsAdds: readonly AddAction[] = [
  {
    id: 'meals.grocery',
    label: 'Grocery item',
    icon: IconShoppingCart,
    sheet: groceryAddSheet.id,
    who: 'anyone',
    rank: 20,
  },
  {
    id: 'meals.dinner',
    label: 'Dinner',
    icon: IconToolsKitchen2,
    sheet: dinnerAddSheet.id,
    who: 'parents',
    rank: 40,
  },
];
