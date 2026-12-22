import { Box, Menu } from '@mantine/core';
import { IconDots } from '@tabler/icons-react';
import { useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import { ArrangeButton, Board, Page, useFamily } from '@/shared/board';
import { Badge, Button, Icon, Notice, pick } from '@/shared/ds';
import { GoalForm } from './parts/GoalForm';
import { GOAL_TILE, goalPlacement, useGoalsHome, usePersonGoals } from './goalsBoard';
import classes from './GoalsPage.module.css';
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
  const { people: family } = useFamily();
  const navigate = useNavigate();
  const { personId } = useParams();
  const { goals, links, add } = useGoals();
  const [isAdding, setIsAdding] = useState(false);
  const [isArranging, setIsArranging] = useState(false);

  const person = family.find((candidate) => String(candidate.id) === personId);
  const home = useGoalsHome();
  const theirs = usePersonGoals(person?.id, goals);
  const layout = person ? theirs : home;
  // Someone who may no longer arrange (a parent who signed out) is not left arranging.
  const isArrangingNow = isArranging && layout.canArrange;
  const hasGoals = layout.items.some(
    (placement) =>
      placement.widget === GOAL_TILE &&
      goals.some((goal) => goalPlacement(goal).id === placement.id),
  );
  const hasKept = goals.some(
    (goal) => goal.isParentsOnly === true && (!person || goal.ownerIds.includes(person.id)),
  );

  return (
    <Page
      isSample
      title={person ? `${person.name}'s goals · ${sampleYear.year}` : `Goals · ${sampleYear.year}`}
      {...(person ? { parent: '/goals' } : {})}
      faces={{
        href: (id) => (person?.id === id ? '/goals' : `/goals/${id}`),
        label: (name) => `${name}'s goals`,
        ...(person && { activeId: person.id }),
      }}
      actions={
        <>
          <Badge tone="plain" size="lg" visibleFrom="md">
            Draft until the retreat
          </Badge>
          <ArrangeButton
            isArranging={isArrangingNow}
            onChange={setIsArranging}
            layout={layout}
            {...(person ? { personId: person.id } : {})}
          />
          {/* On a phone the two pages the family visits less often sit behind one menu. */}
          <Button
            kind="quiet"
            visibleFrom="sm"
            onClick={() => {
              void navigate('/goals/year');
            }}
          >
            Our year
          </Button>
          <Button
            kind="quiet"
            visibleFrom="sm"
            onClick={() => {
              void navigate('/goals/reset');
            }}
          >
            Sunday reset
          </Button>
          <Box hiddenFrom="sm">
            <Menu position="bottom-end" withArrow>
              <Menu.Target>
                <Button kind="quiet" aria-label="More">
                  <Icon of={IconDots} />
                </Button>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Item
                  className={pick(classes, 'moreItem')}
                  onClick={() => {
                    void navigate('/goals/year');
                  }}
                >
                  Our year
                </Menu.Item>
                <Menu.Item
                  className={pick(classes, 'moreItem')}
                  onClick={() => {
                    void navigate('/goals/reset');
                  }}
                >
                  Sunday reset
                </Menu.Item>
              </Menu.Dropdown>
            </Menu>
          </Box>
          <Button
            kind="family"
            onClick={() => {
              setIsAdding(true);
            }}
          >
            Add a goal
          </Button>
        </>
      }
    >
      <Box className={pick(classes, 'roomy')}>
        <Board
          layout={layout}
          isArranging={isArrangingNow}
          {...(person ? { personId: person.id } : {})}
        />
      </Box>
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
        people={family}
        pillars={pillars}
        links={links}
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
    </Page>
  );
}
