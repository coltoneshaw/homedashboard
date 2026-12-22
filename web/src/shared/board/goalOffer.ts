import type { ComponentType } from 'react';
import type { IconPicture } from '@/shared/ds';

/**
The screen half of something a module offers as a goal. The offer itself is
the server's; this adds what only the web can hold.
*/
export interface GoalOfferUi {
  /**
  The offer's key: "money.balance". Starts with the module's id.
  */
  type: string;
  /**
  Drawn in the picker and on the goal's tiles, through the kit's Icon.
  */
  icon: IconPicture;
  /**
  An extra panel in the opened goal: the plates for the next lift.
  */
  Detail?: ComponentType<{ goalId: string }>;
}

/**
Declares what a module offers as a goal, on the screen. The shape is checked
here so a manifest reads as plain data.
*/
export function defineGoalOffer(offer: GoalOfferUi): GoalOfferUi {
  return offer;
}
