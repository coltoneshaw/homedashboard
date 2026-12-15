import { Box, SimpleGrid, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import {
  Badge,
  Button,
  goalStanding,
  GoalStatus,
  PageBar,
  PersonAvatar,
  samplePeople,
  SchemeToggle,
  Text,
  Tile,
  Title,
} from '@/shared/ds';
import { Screen, WidgetSlot } from '@/shared/board';
import { sampleNextWeek } from './resetFixtures';
import { logLabel, useGoals } from './goalsStore';

/**
The Sunday reset: fifteen minutes, all together. Look back at the week,
check in on each shared goal, and set up the week to come. Drafted on
sample data: the jobs are the Chores module's own tile, the goals are the live
ones, and "Start the week" only lasts while the app is open.
*/
export function ResetPage() {
  const navigate = useNavigate();
  const { goals, log } = useGoals();
  const [set, setSet] = useState<Readonly<Record<string, boolean>>>({});
  const [isStarted, setIsStarted] = useState(false);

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
              <Badge tone="plain" size="lg">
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
          <WidgetSlot widget="chores.week" isEmbedded />
          <Text mt="auto" kind="strong">
            {sampleNextWeek.streak}
          </Text>
        </Tile>
        <Tile label="2 · Check in on goals" isRaised h="100%">
          {shared.map((goal) => {
            const label = logLabel(goal.progress);
            return (
              <Group key={goal.id} justify="space-between" gap="sm">
                <Stack gap={0}>
                  <Text kind="strong" lineClamp={1}>
                    {goal.title}
                  </Text>
                  <Text tone="quiet" size="sm">
                    {goalStanding(goal.progress)}
                  </Text>
                </Stack>
                <Group gap="xs" wrap="nowrap">
                  <GoalStatus status={goal.status} />
                  {label === undefined ? null : (
                    <Button
                      size="compact-md"
                      kind="quiet"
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
            <Text kind="strong">Then each of us:</Text>
            {samplePeople.map((person) => (
              <Button
                key={person.id}
                kind="quiet"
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
                      <Text kind="strong" size="lg">
                        {item.title}
                      </Text>
                      <Text tone="quiet">{item.detail}</Text>
                    </Stack>
                    {isSet ? (
                      <Badge tone="plain" size="lg">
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
