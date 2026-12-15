import { Badge, Box, Button, SimpleGrid, Group, Progress, Stack, Text, Title } from '@mantine/core';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import {
  GoalStatus,
  goalStanding,
  PageBar,
  PersonAvatar,
  samplePeople,
  SchemeToggle,
  Tile,
} from '@/shared/ds';
import { Screen } from '@/shared/board';
import { sampleChores, sampleChoresDone } from '@/modules/chores/choresFixtures';
import { sampleNextWeek } from './resetFixtures';
import { logLabel, useGoals } from './goalsStore';

/**
The Sunday reset: fifteen minutes, all together. Look back at the week,
check in on each shared goal, and set up the week to come. Drafted on
sample data: the jobs come from the Chores sample, the goals are the live
ones, and "Start the week" only lasts while the app is open.
*/
export function ResetPage() {
  const navigate = useNavigate();
  const { goals, log } = useGoals();
  const [set, setSet] = useState<Readonly<Record<string, boolean>>>({});
  const [isStarted, setIsStarted] = useState(false);

  const people = sampleChores.map((person) => {
    const jobs = [...person.weekly, ...person.monthly];
    const done = jobs.filter((job) => sampleChoresDone[job.id] === true);
    return {
      ...person,
      total: jobs.length,
      done: done.length,
      stars: done.reduce((sum, job) => sum + job.stars, 0),
    };
  });
  const total = people.reduce((sum, person) => sum + person.total, 0);
  const done = people.reduce((sum, person) => sum + person.done, 0);
  const stars = people.reduce((sum, person) => sum + person.stars, 0);

  const shared = goals.filter(
    (goal) =>
      goal.ownerIds.length !== 1 &&
      goal.isParentsOnly !== true &&
      goal.isOnHome === true &&
      goal.progress.kind !== 'group',
  );

  return (
    <Screen
      active="/goals"
      people={samplePeople}
      header={
        <PageBar
          title="Sunday reset"
          onBack={() => {
            void navigate('/goals');
          }}
          actions={
            <>
              <Badge variant="default" size="lg">
                15 to 20 minutes, all together
              </Badge>
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <SimpleGrid cols={{ base: 1, md: 3 }} spacing="lg" flex={1}>
        <Tile label="1 · How did last week go?" isRaised h="100%">
          <Group align="baseline" gap="sm">
            <Title order={1}>{`${done} of ${total}`}</Title>
            <Text size="lg" fw={700}>
              jobs done
            </Text>
          </Group>
          <Badge color="sun" size="lg">{`${stars} stars added to the bank`}</Badge>
          <Stack gap="md" mt="md">
            {people.map((person) => (
              <Group key={person.id} wrap="nowrap" gap="md">
                <PersonAvatar name={person.name} color={person.color} size="md" />
                <Text fw={700} w="6em">
                  {person.name}
                </Text>
                <Progress
                  flex={1}
                  size="xl"
                  value={(person.done / person.total) * 100}
                  color={person.color}
                  aria-label={`${person.name}: ${person.done} of ${person.total} jobs done`}
                />
                <Text fw={700}>{`${person.done}/${person.total}`}</Text>
              </Group>
            ))}
          </Stack>
          <Text mt="auto" fw={700}>
            {sampleNextWeek.streak}
          </Text>
        </Tile>
        <Tile label="2 · Check in on goals" isRaised h="100%">
          {shared.map((goal) => {
            const label = logLabel(goal.progress);
            return (
              <Group key={goal.id} justify="space-between" gap="sm">
                <Stack gap={0}>
                  <Text fw={700} lineClamp={1}>
                    {goal.title}
                  </Text>
                  <Text c="dimmed" size="sm">
                    {goalStanding(goal.progress)}
                  </Text>
                </Stack>
                <Group gap="xs" wrap="nowrap">
                  <GoalStatus status={goal.status} />
                  {label === undefined ? null : (
                    <Button
                      size="compact-md"
                      variant="default"
                      aria-label={`${label}: ${goal.title}`}
                      onClick={() => {
                        log(goal.id);
                      }}
                    >
                      {label}
                    </Button>
                  )}
                </Group>
              </Group>
            );
          })}
          <Group mt="auto" gap="sm">
            <Text fw={700}>Then each of us:</Text>
            {samplePeople.map((person) => (
              <Button
                key={person.id}
                variant="default"
                leftSection={<PersonAvatar name={person.name} color={person.color} size="sm" />}
                onClick={() => {
                  void navigate(`/goals/${person.id}`);
                }}
              >
                {person.name}
              </Button>
            ))}
          </Group>
        </Tile>
        <Tile tone="sun" label="3 · Set up next week" isRaised h="100%">
          {sampleNextWeek.items.map((item) => {
            const isSet = set[item.id] ?? false;
            return (
              <Box key={item.id}>
                <Tile>
                  <Group justify="space-between" gap="sm">
                    <Stack gap={0}>
                      <Text fw={700} size="lg">
                        {item.title}
                      </Text>
                      <Text c="dimmed">{item.detail}</Text>
                    </Stack>
                    {isSet ? (
                      <Badge variant="default" size="lg">
                        {item.done}
                      </Badge>
                    ) : (
                      <Button
                        onClick={() => {
                          setSet((previous) => ({ ...previous, [item.id]: true }));
                        }}
                      >
                        {item.action}
                      </Button>
                    )}
                  </Group>
                </Tile>
              </Box>
            );
          })}
          <Stack gap="xs" mt="auto">
            {isStarted ? (
              <>
                <Title order={3}>The week is set. See you next Sunday.</Title>
                <Button
                  size="xl"
                  onClick={() => {
                    void navigate('/today');
                  }}
                >
                  Go to Today
                </Button>
              </>
            ) : (
              <Button
                size="xl"
                onClick={() => {
                  setIsStarted(true);
                }}
              >
                Start the week
              </Button>
            )}
          </Stack>
        </Tile>
      </SimpleGrid>
    </Screen>
  );
}
