import { Box } from '@mantine/core';
import { useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import { ArrangeButton, Board, Page, useFamily, useShouldShowParentButtons } from '@/shared/board';
import { Button, Callout, Notice, pick } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalList } from './api/useGoalList';
import { GoalFormDialog } from './forms/GoalFormDialog';
import {
  goalPlacements,
  goalTilesMade,
  goalTileGone,
  useGoalsHome,
  usePersonGoals,
} from './goalsBoard';
import classes from './GoalsPage.module.css';

/**
The Goals screen. The main page is a board of the goals the family has, each
a tile. A face in the dock shows that person's goals. A tap opens a goal
full screen. "Arrange" lets a parent drag tiles into a new order and drag a
corner to resize.
*/
export function GoalsPage() {
  const family = useFamily();
  const { personId } = useParams();
  // One person's goals wait for the family to say who they are: until then,
  // or when it cannot be read, the page would read as everyone's.
  if (personId === undefined || family.status === 'ready') return <GoalsBoard />;
  return (
    <Page>
      {family.status === 'failed' ? (
        <Callout kind="error" title="Could not load the family" />
      ) : null}
    </Page>
  );
}

function GoalsBoard() {
  const { people: family } = useFamily();
  const { personId } = useParams();
  const person = family.find((candidate) => String(candidate.id) === personId);
  const list = useGoalList(person ? { personId: person.id, state: 'active' } : { state: 'active' });
  const tiles = list.data
    ? goalPlacements(list.data.goals, {
        isMoreForParents: list.data.isMoreForParents,
        withYear: !person,
      })
    : [];
  const home = useGoalsHome(
    tiles,
    !person && list.data ? goalTilesMade(list.data.goals) : [],
    list.data ? goalTileGone(list.data.goals) : undefined,
  );
  const theirs = usePersonGoals(person?.id, tiles);
  const layout = person ? theirs : home;
  const [isArranging, setIsArranging] = useState(false);
  // Someone who may no longer arrange (a parent who signed out) is not left arranging.
  const isArrangingNow = isArranging && layout.canArrange;
  const isShowingParentButtons = useShouldShowParentButtons();
  const [isAdding, setIsAdding] = useState(false);
  const arrange = (
    <ArrangeButton
      isArranging={isArrangingNow}
      onChange={setIsArranging}
      layout={layout}
      {...(person ? { personId: person.id } : {})}
    />
  );
  return (
    <Page
      title={person ? `${person.name}'s goals` : 'Goals'}
      {...(person ? { parent: '/goals' } : {})}
      faces={{
        href: (id) => (person?.id === id ? '/goals' : `/goals/${id}`),
        ...(person && { activeId: person.id }),
      }}
      actions={
        <>
          {isShowingParentButtons ? (
            <Button
              onClick={() => {
                setIsAdding(true);
              }}
            >
              Add goal
            </Button>
          ) : null}
          {isArrangingNow ? arrange : null}
        </>
      }
      // Arrange folds into More with the screen's controls; Done, while arranging, stays.
      tools={
        <>
          {isArrangingNow ? null : arrange}
          <PageLinks />
        </>
      }
    >
      <QueryState query={list} errorTitle="Could not load the goals">
        {({ goals }) => (
          <>
            <Box className={pick(classes, 'roomy')}>
              <Board
                layout={layout}
                isArranging={isArrangingNow}
                fits
                {...(person ? { personId: person.id } : {})}
              />
            </Box>
            {goals.length > 0 ? null : (
              <Notice
                kind="empty"
                title={person ? `${person.name} has no goals` : 'No goals yet'}
              />
            )}
          </>
        )}
      </QueryState>
      <GoalFormDialog
        isOpen={isAdding}
        onClose={() => {
          setIsAdding(false);
        }}
        owners={person ? [person.id] : []}
      />
    </Page>
  );
}

/**
Our year and Sunday reset. On a narrow header they fold under More with the page's other controls.
*/
function PageLinks() {
  const navigate = useNavigate();
  return (
    <>
      <Button
        kind="quiet"
        onClick={() => {
          void navigate('/goals/year');
        }}
      >
        Our year
      </Button>
      <Button
        kind="quiet"
        onClick={() => {
          void navigate('/goals/reset');
        }}
      >
        Sunday reset
      </Button>
    </>
  );
}
