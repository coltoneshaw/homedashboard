import { Box, Button, Text } from '@mantine/core';
import { useState } from 'react';
import { Link } from 'react-router';
import {
  GoalCard,
  GoalDrawing,
  GoalForm,
  GoalSheet,
  goalStanding,
  Notice,
  samplePeople,
} from '@/shared/ds';
import { pillars } from '@/features/goals/goalsFixtures';
import type { Goal } from '@/features/goals/goalsFixtures';
import { logLabel, useGoals } from '@/features/goals/goalsStore';
import { MANY_GOALS, pick } from './personStyles';

const ownersOf = (goal: Goal) => samplePeople.filter((person) => goal.ownerIds.includes(person.id));

/**
One person's goals down a column, each drawn as it is on the Goals screen.
Tapping one opens it full screen to log, edit or remove it; changes go to
the shared goals store, so the Goals screen shows them too.
*/
export function MyGoals({ person }: { person: { id: number; name: string } }) {
  const { goals, update, remove, log } = useGoals();
  const [openId, setOpenId] = useState<string>();
  const [editingId, setEditingId] = useState<string>();

  const mine = goals.filter(
    // Goals kept behind the parent PIN stay off the wall, even on a parent's own page.
    (goal) => goal.ownerIds.includes(person.id) && goal.isParentsOnly !== true,
  );
  const open = mine.find((goal) => goal.id === openId);
  const editing = mine.find((goal) => goal.id === editingId);
  const openLabel = open ? logLabel(open.progress) : undefined;

  return (
    <>
      <Text variant="label">My goals</Text>
      {mine.length === 0 ? (
        <Notice
          kind="empty"
          title="No goals yet"
          action={
            <Button component={Link} to={`/goals/${person.id}`} variant="default">
              Add one on Goals
            </Button>
          }
        />
      ) : null}
      <Box className={pick('goals')} data-goals={mine.length > MANY_GOALS ? 'many' : 'few'}>
        {mine.map((goal) => {
          const owners = ownersOf(goal);
          const [only] = owners;
          return (
            <GoalCard
              key={goal.id}
              title={goal.title}
              pillar={goal.pillar}
              owners={owners}
              status={goal.status}
              {...(goal.progress.kind === 'countdown'
                ? {}
                : { standing: goalStanding(goal.progress) })}
              onOpen={() => {
                setOpenId(goal.id);
              }}
            >
              <GoalDrawing
                progress={goal.progress}
                label={goal.title}
                isFilling
                {...(only && owners.length === 1 ? { color: only.color } : {})}
              />
            </GoalCard>
          );
        })}
      </Box>

      <GoalSheet
        {...(open ? { goal: { ...open, owners: ownersOf(open) } } : {})}
        {...(openLabel === undefined ? {} : { logLabel: openLabel })}
        onLog={() => {
          if (open) log(open.id);
        }}
        onEdit={() => {
          setEditingId(openId);
        }}
        onRemove={() => {
          if (open) remove(open.id);
          setOpenId(undefined);
        }}
        onClose={() => {
          setOpenId(undefined);
        }}
      />

      <GoalForm
        isOpen={editing !== undefined}
        onClose={() => {
          setEditingId(undefined);
        }}
        people={samplePeople}
        pillars={pillars}
        {...(editing ? { editing } : {})}
        onSave={({ title, pillar, ownerIds, status, due, why }) => {
          if (editing) {
            update(editing.id, {
              title,
              pillar,
              ownerIds,
              status,
              ...(due && { due }),
              ...(why && { why }),
            });
          }
          setEditingId(undefined);
        }}
      />
    </>
  );
}
