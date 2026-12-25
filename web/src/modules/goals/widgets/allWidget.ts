import { defineWidget } from '@/shared/board';
import { AllGoalsTile } from '../lists/AllGoalsTile';
import type { AllGoalsSettings } from '../lists/AllGoalsTile';
import { AllGoalsPreview } from '../lists/listPreviews';
import { noGoals } from './emptyGoals';

/**
A module's id as a setting: the id shape the server accepts, else none. A
tile with none shows every goal the reader may see.
*/
export function parseAllGoals(raw: unknown): AllGoalsSettings {
  const module = typeof raw === 'object' && raw !== null && 'module' in raw ? raw.module : '';
  return {
    module: typeof module === 'string' && /^[a-z][a-z0-9]{0,29}$/.test(module) ? module : '',
  };
}

export const allWidget = defineWidget({
  id: 'goals.all',
  name: 'Our goals',
  sizes: ['2x1', '2x2'],
  // A module's own page sets `module` in its board's defaults to show the goals that follow it.
  parse: parseAllGoals,
  emptyState: noGoals,
  Preview: AllGoalsPreview,
  Component: AllGoalsTile,
});
