import type { WidgetMakeProperties } from '@/shared/board';
import { GoalFormDialog } from '../forms/GoalFormDialog';
import { GOAL_TILE, sizeOfGoal } from '../goalsBoard';

/**
Adds a goal from the gallery and places its tile: for the person whose board
it is when it is one person's. Cancel places nothing.
*/
export function GoalMakeForm({ personId, onMade, onClose }: WidgetMakeProperties) {
  return (
    <GoalFormDialog
      isOpen
      {...(personId !== undefined && { owners: [personId] })}
      onClose={onClose}
      onMade={(goal) => {
        onMade({
          id: `${GOAL_TILE}:${String(goal.seriesId)}`,
          label: goal.title,
          size: sizeOfGoal(goal),
          settings: { seriesId: goal.seriesId },
        });
      }}
    />
  );
}
