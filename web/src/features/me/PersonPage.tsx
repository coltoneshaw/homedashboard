import { Box, Button, Group, Stack, Text, UnstyledButton } from '@mantine/core';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import {
  FacePicker,
  PageBar,
  PersonAvatar,
  samplePeople,
  SchemeToggle,
  Tile,
  WallScreen,
} from '@/shared/ds';
import { sampleChores, sampleChoresDone } from '@/features/chores/choresFixtures';
import { useGoals } from '@/features/goals/goalsStore';
import { sampleCards, sampleDone } from '@/features/today/todayFixtures';
import { sampleDate, sampleNowMinutes, samplePersonDays } from './meFixtures';
import { MyDay, WhatsNext } from './MyDay';
import { MyGoals } from './MyGoals';
import { MyJobs, MyStars } from './MyJobs';
import { MANY_GOALS, pick } from './personStyles';
import { QuickTodos } from './QuickTodos';

interface Todo {
  id: string;
  title: string;
  isDone: boolean;
}

/**
Each grown-up's quick list starts with what Today has for them.
*/
const startingTodos: Readonly<Record<number, readonly Todo[]>> = Object.fromEntries(
  sampleCards.map((card) => [
    card.id,
    card.todos.map((todo) => ({ ...todo, isDone: sampleDone[todo.id] ?? false })),
  ]),
);

/**
One person's own dashboard, reached by tapping their face in the dock:
their day, their jobs and stars, and their goals. A kid gets it bigger with
the very next thing in huge type; a grown-up gets a quick to-do list and
the way into Admin. Drafted on sample data: ticks and to-dos last only on
this screen, goals are shared with the Goals screen.
*/
export function PersonPage() {
  const navigate = useNavigate();
  const { personId } = useParams();
  const [done, setDone] = useState<Readonly<Record<string, boolean>>>(sampleChoresDone);
  const [todos, setTodos] = useState(startingTodos);
  const { goals } = useGoals();

  const dock = sampleChores.map((each) => ({
    id: each.id,
    name: each.name,
    color: each.color,
    left: [...each.weekly, ...each.monthly].filter((chore) => done[chore.id] !== true).length,
  }));

  const person = samplePeople.find((candidate) => String(candidate.id) === personId);
  const day = samplePersonDays.find((candidate) => candidate.id === person?.id);
  const chores = sampleChores.find((candidate) => candidate.id === person?.id);

  if (!person || !day || !chores) {
    return (
      <WallScreen
        active=""
        people={dock}
        header={<PageBar title="Nobody here by that name" actions={<SchemeToggle />} />}
      >
        <Stack flex={1} justify="center">
          <Tile label="Who are you?" hint="Tap your face" h="auto">
            <Box py="xl">
              <FacePicker
                people={samplePeople}
                onPick={(id) => {
                  void navigate(`/me/${id}`);
                }}
              />
            </Box>
          </Tile>
        </Stack>
      </WallScreen>
    );
  }

  const { isKid } = day;
  const weekly = chores.weekly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false }));
  const monthly = chores.monthly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false }));
  const jobs = [...weekly, ...monthly];
  const stars = jobs.filter((job) => job.isDone).reduce((sum, job) => sum + job.stars, 0);
  const starsToEarn = jobs.reduce((sum, job) => sum + job.stars, 0);
  const mine = todos[person.id] ?? [];
  const goalCount = goals.filter(
    (goal) => goal.ownerIds.includes(person.id) && goal.isParentsOnly !== true,
  ).length;

  const setMine = (next: readonly Todo[]) => {
    setTodos((previous) => ({ ...previous, [person.id]: next }));
  };

  return (
    <WallScreen
      active=""
      people={dock}
      header={
        <Group gap="md" wrap="nowrap" align="center">
          <PersonAvatar name={person.name} color={person.color} size="xl" />
          <Box flex={1} miw={0}>
            <PageBar
              title={`${person.name}'s day`}
              actions={
                <>
                  <Group
                    gap="xs"
                    wrap="nowrap"
                    role="group"
                    aria-label="Switch to someone else"
                    visibleFrom="sm"
                  >
                    <Text size="sm" fw={700} visibleFrom="lg">
                      Switch to
                    </Text>
                    {samplePeople
                      .filter((each) => each.id !== person.id)
                      .map((each) => (
                        <UnstyledButton
                          key={each.id}
                          component={Link}
                          to={`/me/${each.id}`}
                          aria-label={`Switch to ${each.name}`}
                        >
                          <PersonAvatar name={each.name} color={each.color} />
                        </UnstyledButton>
                      ))}
                  </Group>
                  {isKid ? null : (
                    <Button component={Link} to="/admin" variant="default">
                      Admin
                    </Button>
                  )}
                  <Button component={Link} to="/today">
                    Back to Today
                  </Button>
                  <SchemeToggle />
                </>
              }
            />
          </Box>
        </Group>
      }
    >
      <Box className={pick('fit')}>
        <Box className={pick('columns')} data-goals={goalCount > MANY_GOALS ? 'many' : 'few'}>
          <Box className={pick('column')}>
            {isKid ? (
              <Box className={pick('share')}>
                <WhatsNext events={day.events} now={sampleNowMinutes} />
              </Box>
            ) : null}
            <Box className={pick('share')}>
              <MyDay events={day.events} now={sampleNowMinutes} date={sampleDate} isBig={isKid} />
            </Box>
            {isKid ? null : (
              <Box className={pick('share')}>
                <QuickTodos
                  todos={mine}
                  onToggle={(id, isDone) => {
                    setMine(mine.map((todo) => (todo.id === id ? { ...todo, isDone } : todo)));
                  }}
                  onAdd={(title) => {
                    setMine([
                      ...mine,
                      { id: `quick-${person.id}-${mine.length}`, title, isDone: false },
                    ]);
                  }}
                />
              </Box>
            )}
          </Box>
          <Box className={pick('column')}>
            <Box className={pick('share')}>
              <MyJobs
                color={person.color}
                weekly={weekly}
                monthly={monthly}
                onToggle={(id, isDone) => {
                  setDone((previous) => ({ ...previous, [id]: isDone }));
                }}
              />
            </Box>
            <Box>
              <MyStars
                label={isKid ? 'Stars I earned this week' : 'My stars this week'}
                color={person.color}
                earned={stars}
                total={starsToEarn}
              />
            </Box>
          </Box>
          <Box className={pick('column')}>
            <MyGoals person={person} />
          </Box>
        </Box>
      </Box>
    </WallScreen>
  );
}
