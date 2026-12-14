import { Link } from 'react-router';
import type { GoalSlice } from '@/lib/wire';
import { PillButton } from '@/shared/wall/PillButton';
import { cx } from '@/shared/wall/cx';
import classes from './GoalQuickLogButton.module.css';
import { useQuickLogGoal } from './useQuickLogGoal';

interface GoalQuickLogButtonProperties {
  slice: GoalSlice;
  size?: 'md' | 'lg';
}

/**
The one-tap button on a dashboard's goal: "I finished a book". It draws
nothing for a goal with no quick action. After a tap it says so and points at
the goal page, which is where a mistake is undone.
*/
export function GoalQuickLogButton({ slice, size = 'md' }: GoalQuickLogButtonProperties) {
  const log = useQuickLogGoal();
  if (slice.actionLabel === '') return null;
  return (
    <div className={cx(classes, 'root')}>
      {log.isSuccess && (
        <Link to={`/goals/${slice.goalId}`} role="status" className={cx(classes, 'note')}>
          Logged. Undo on the goal page.
        </Link>
      )}
      {log.isError && (
        <span role="alert" className={cx(classes, 'note', 'refused')}>
          {log.error.message}
        </span>
      )}
      <PillButton
        variant="dark"
        size={size}
        disabled={log.isPending}
        onPress={() => {
          log.mutate(slice.goalId);
        }}
      >
        {slice.actionLabel}
      </PillButton>
    </div>
  );
}
