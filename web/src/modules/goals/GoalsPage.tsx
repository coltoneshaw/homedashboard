import { Badge, Button } from '@mantine/core';
import { IconLayoutDashboard } from '@tabler/icons-react';
import { useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import { Board, Screen } from '@/shared/board';
import { GoalForm, Notice, PageBar, samplePeople, SchemeToggle } from '@/shared/ds';
import { goalLinks } from './goalLinks';
import { GOAL_TILE, goalPlacement, useGoalsHome, usePersonGoals } from './goalsBoard';
import { pillars, sampleYear } from './goalsFixtures';
import { useGoals } from './goalsStore';
import { startingProgress } from './newGoal';

/**
The Goals screen, drafted on the family's plan. The main page is a board
of the goals the family chose to put there, each a tile whose size and
drawing are its own settings. A face in the dock shows that person's goals.
A tap opens a goal full screen. "Arrange" lets a parent drag tiles into a
new order, drag a corner to resize, and take goals off the page or put them
back. Goals last only while the app is open until the Goals endpoints exist.
*/
export function GoalsPage() {
  const navigate = useNavigate();
  const { personId } = useParams();
  const { goals, add } = useGoals();
  const [isAdding, setIsAdding] = useState(false);
  const [isArranging, setIsArranging] = useState(false);

  const person = samplePeople.find((candidate) => String(candidate.id) === personId);
  const home = useGoalsHome();
  const theirs = usePersonGoals(person?.id, goals);
  const layout = person ? theirs : home;
  const hasGoals = layout.items.some(
    (placement) =>
      placement.widget === GOAL_TILE &&
      goals.some((goal) => goalPlacement(goal).id === placement.id),
  );
  const hasKept = goals.some(
    (goal) => goal.isParentsOnly === true && (!person || goal.ownerIds.includes(person.id)),
  );

  return (
    <Screen
      active="/goals"
      people={samplePeople}
      faces={{
        href: (id) => (person?.id === id ? '/goals' : `/goals/${id}`),
        label: (name) => `${name}'s goals`,
        ...(person && { activeId: person.id }),
      }}
      header={
        <PageBar
          title={
            person ? `${person.name}'s goals · ${sampleYear.year}` : `Goals · ${sampleYear.year}`
          }
          {...(person
            ? {
                onBack: () => {
                  void navigate('/goals');
                },
              }
            : {})}
          actions={
            <>
              <Badge variant="default" size="lg" visibleFrom="md">
                Draft until the retreat
              </Badge>
              <Button
                variant={isArranging ? 'filled' : 'default'}
                aria-pressed={isArranging}
                leftSection={<IconLayoutDashboard aria-hidden />}
                onClick={() => {
                  setIsArranging((previous) => !previous);
                }}
              >
                {isArranging ? 'Done arranging' : 'Arrange'}
              </Button>
              <Button
                variant="default"
                onClick={() => {
                  void navigate('/goals/year');
                }}
              >
                Our year
              </Button>
              <Button
                variant="default"
                onClick={() => {
                  void navigate('/goals/reset');
                }}
              >
                Sunday reset
              </Button>
              <Button
                color="sun"
                onClick={() => {
                  setIsAdding(true);
                }}
              >
                Add a goal
              </Button>
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <Board
        layout={layout}
        isArranging={isArranging}
        {...(person ? { personId: person.id } : {})}
      />
      {hasGoals || hasKept ? null : (
        <Notice
          kind="empty"
          title={person ? `${person.name} has no goals yet` : 'No goals on the main page yet'}
        />
      )}

      <GoalForm
        isOpen={isAdding}
        onClose={() => {
          setIsAdding(false);
        }}
        people={samplePeople}
        pillars={pillars}
        links={goalLinks}
        {...(person ? { startOwnerIds: [person.id] } : {})}
        onSave={(values) => {
          const { title, pillar, ownerIds, due, why, linkId } = values;
          const progress = startingProgress(values);
          const id = add({
            title,
            pillar,
            ownerIds,
            ...(due && { due }),
            ...(why && { why }),
            status: 'on-track',
            progress,
            ...(linkId && { linkId }),
          });
          // A new goal shows where it was made: on the main page, or on its owner's.
          if (!person) home.add(goalPlacement({ id, progress }));
          setIsAdding(false);
        }}
      />
    </Screen>
  );
}
