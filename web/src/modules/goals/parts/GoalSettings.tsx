import type { TileSize } from '@/shared/ds';
import type { GoalDisplay } from './goalProgress';

/**
One change made on the settings of a goal.
*/
export interface GoalSettingsChange {
  size?: TileSize;
  display?: GoalDisplay;
  isOnHome?: boolean;
  isParentsOnly?: boolean;
  /**
  The overarching goal it sits under. Empty for a goal that stands alone.
  */
  groupId?: string;
  /**
  What it follows for its number. Empty for a goal the family keeps up by hand.
  */
  linkId?: string;
}
