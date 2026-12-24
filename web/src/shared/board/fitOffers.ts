import type { Offer } from '@/shared/ds';
import type { Placement, Widget } from './widget';

/**
What a fitted board may draw each tile at, by the tiles it draws: every size
its widget offers. Only a board still showing its defaults is fitted to the
page: a size and an order someone set (the board is arranged) are drawn as
set, and so is a board whose tiles are not known yet (held). Nothing then.
*/
export function fitOffers({
  shown,
  widget,
  isArranged,
  isHeld,
}: {
  shown: readonly Placement[];
  widget: (id: string) => Widget | undefined;
  isArranged: boolean;
  isHeld: boolean;
}): Offer[] | undefined {
  if (isArranged || isHeld) return undefined;
  return shown.flatMap((placement) => {
    const found = widget(placement.widget);
    return found
      ? { sizes: found.sizes, ...(found.lastSizes && { lastSizes: found.lastSizes }) }
      : [];
  });
}
