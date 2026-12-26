import type { IconPicture } from '@/shared/ds';

/**
One thing the dock's Add list offers: picking it opens the module's own add
box, a sheet it already has. The household orders the list and turns entries
on or off; who may really add stays the module's own endpoint rule.
*/
export interface AddAction {
  /**
  "module.name": `me.todo`. The household's list keeps it by this.
  */
  id: string;
  /**
  What the entry says: "Grocery item".
  */
  label: string;
  icon: IconPicture;
  /**
  The id of the module's own sheet that picking it opens.
  */
  sheet: string;
  /**
  Who it is offered to: anyone, or only where a parent's buttons show (a
  parent, or a bare wall that asks for a PIN when it saves).
  */
  who: 'anyone' | 'parents';
  /**
  Where it sits before the household orders the list: lower first.
  */
  rank: number;
  /**
  Left out of the list until a parent turns it on.
  */
  isOffAtFirst?: boolean;
}
