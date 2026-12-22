import { GoalCard } from './GoalCard';
import { GoalDrawing } from './GoalDrawing';
import { previewGoal, previewTrack } from './previewGoal';

/**
The goal tile as the gallery shows it.
*/
export function GoalPreview() {
  return (
    <GoalCard goal={previewGoal} track={previewTrack} owners={[]} standing={previewTrack.standing}>
      <GoalDrawing goal={previewGoal} track={previewTrack} isFilling />
    </GoalCard>
  );
}
