import type { MealIngredient } from '@/lib/wire';

/**
One ingredient as a row reads it. The server scales `quantity` and `unit`, and
`text` is the line as the recipe wrote it, so with a quantity the row is the
scaled amount and the name. Without one the line leads, as written, and the
name only follows when it says something else. Nothing is made up.
*/
export function ingredientRow(item: MealIngredient) {
  const hasQuantity = item.quantity !== undefined;
  const lead = hasQuantity ? item.name || item.text : item.text || item.name;
  const isSame = item.name.trim().toLowerCase() === lead.trim().toLowerCase();
  const extra = [!hasQuantity && !isSame && item.name ? item.name : '', item.note]
    .filter(Boolean)
    .join(', ');
  return {
    id: String(item.id),
    lead,
    ...(hasQuantity && { quantity: item.quantity }),
    ...(hasQuantity && item.unit && { unit: item.unit }),
    ...(extra && { detail: extra }),
  };
}
