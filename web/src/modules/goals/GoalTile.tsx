import { useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { displayOf } from './goalDisplay';
import { GOAL_SHEET } from './goalsBoard';
import { useGoals } from './goalsStore';
import { GoalTileSettings } from './GoalTileSettings';
import { GoalCardContent } from './parts/GoalCard';
import { GoalDrawing } from './parts/GoalDrawing';
import { GoalStatus } from './parts/GoalStatus';
import type { GoalDisplay } from './parts/goalProgress';
import { goalStanding } from './parts/goalProgress';
import { wireDisplay, wireOf } from './sampleWire';

/**
Drawings that already say where the goal stands, so the tile needs no line of words as well.
*/
const saysItself: ReadonlySet<GoalDisplay> = new Set(['ring', 'number', 'trend']);

/**
One goal on a board: what it is, whose it is, how it is going, and its
drawing. A family goal is a plain tile that says "Family" in its label row. A tap opens it full screen; its
settings change how it is drawn and where it shows.
*/
export function GoalTile({ settings }: WidgetProperties<{ goalId: string }>) {
  const { people: family } = useFamily();
  const { goals } = useGoals();
  const frame = useFrame();
  const { open } = useOpenSheet();
  const goal = goals.find((each) => each.id === settings.goalId);
  if (!goal) return null;
  const owners = family.filter((person) => goal.ownerIds.includes(person.id));
  const [only] = owners;
  const display = displayOf(goal);
  const wire = wireOf(goal);
  return (
    <WidgetTile
      label={goal.pillar}
      title={goal.title}
      {...(owners.length === 0 ? { hint: 'Family' } : {})}
      status={<GoalStatus track={wire.track} />}
      settings={<GoalTileSettings goal={goal} />}
    >
      <GoalCardContent
        title={goal.title}
        owners={owners}
        {...(saysItself.has(display) ? {} : { standing: goalStanding(goal.progress) })}
        {...(frame?.isArranging
          ? {}
          : {
              onOpen: () => {
                open(GOAL_SHEET, goal.id);
              },
            })}
      >
        <GoalDrawing
          goal={wire.goal}
          track={wire.track}
          parts={wire.parts}
          isFilling
          display={wireDisplay(display)}
          {...(only && owners.length === 1 ? { color: only.color } : {})}
        />
      </GoalCardContent>
    </WidgetTile>
  );
}
