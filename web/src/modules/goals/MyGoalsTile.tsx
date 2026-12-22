import { Box } from '@mantine/core';
import { Link } from 'react-router';
import { useFamily, useFrame, useOpenSheet } from '@/shared/board';
import { Button, Notice, pick, Tile } from '@/shared/ds';
import { GOAL_SHEET } from './goalsBoard';
import { useGoals } from './goalsStore';
import classes from './MyGoalsTile.module.css';
import { GoalCard } from './parts/GoalCard';
import { GoalDrawing } from './parts/GoalDrawing';
import { goalStanding } from './parts/goalProgress';
import { wireOf } from './sampleWire';

/**
More goals than this and they sit two across.
*/
const MANY_GOALS = 3;

/**
The goals of the person a board is for, each drawn as it is on the Goals
screen. Tapping one opens it full screen to log, edit or remove it.
*/
export function MyGoalsTile() {
  const { people: family } = useFamily();
  const personId = useFrame()?.personId;
  const { goals } = useGoals();
  const { open } = useOpenSheet();
  if (personId === undefined) return null;

  const mine = goals.filter(
    // Goals kept behind the parent PIN stay off the wall, even on a parent's own page.
    (goal) => goal.ownerIds.includes(personId) && goal.isParentsOnly !== true,
  );

  return (
    <Tile tone="group" label="My goals">
      {mine.length === 0 ? (
        <Notice
          kind="empty"
          title="No goals yet"
          action={
            <Button component={Link} to={`/goals/${personId}`} kind="quiet">
              Add one on Goals
            </Button>
          }
        />
      ) : null}
      <Box
        className={pick(classes, 'goals')}
        data-goals={mine.length > MANY_GOALS ? 'many' : 'few'}
      >
        {mine.map((goal) => {
          const owners = family.filter((person) => goal.ownerIds.includes(person.id));
          const [only] = owners;
          const wire = wireOf(goal);
          return (
            <GoalCard
              key={goal.id}
              goal={wire.goal}
              track={wire.track}
              owners={owners}
              {...(goal.progress.kind === 'countdown'
                ? {}
                : { standing: goalStanding(goal.progress) })}
              onOpen={() => {
                open(GOAL_SHEET, goal.id);
              }}
            >
              <GoalDrawing
                {...wire}
                isFilling
                {...(only && owners.length === 1 ? { color: only.color } : {})}
              />
            </GoalCard>
          );
        })}
      </Box>
    </Tile>
  );
}
