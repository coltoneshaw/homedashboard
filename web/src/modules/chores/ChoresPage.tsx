import { Grid, Modal, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import {
  ChoreCard,
  FacePicker,
  PageBar,
  RewardTile,
  samplePeople,
  SchemeToggle,
  Sheet,
  SpinWheel,
  StarBank,
  TaskListBlock,
  Tile,
} from '@/shared/ds';
import { Screen } from '@/shared/board';
import { sampleGrabs } from '@/modules/today/todayFixtures';
import { sampleChores, sampleChoresDone, samplePrizes, sampleRewards } from './choresFixtures';

const spinId = 'r-spin';

/**
The Chores screen, drafted on sample data: a column of jobs per person, the
jobs nobody owns, the family's star bank and what the stars can buy. Every
job ticked lights a star in that person's colour. Ticks and spending last
only on this screen until the Chores endpoints exist.
*/
export function ChoresPage() {
  const [done, setDone] = useState<Readonly<Record<string, boolean>>>(sampleChoresDone);
  const [doneBy, setDoneBy] = useState<Readonly<Record<string, number>>>({});
  const [asking, setAsking] = useState<string>();
  const [spent, setSpent] = useState(0);
  const [isWheelOpen, setIsWheelOpen] = useState(false);
  const [turn, setTurn] = useState(0);

  const toggle = (id: string, isDone: boolean) => {
    setDone((previous) => ({ ...previous, [id]: isDone }));
  };

  const columns = sampleChores.map((person) => ({
    ...person,
    weekly: person.weekly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false })),
    monthly: person.monthly.map((chore) => ({ ...chore, isDone: done[chore.id] ?? false })),
  }));

  const grabs = sampleGrabs.map((task) => {
    const by = samplePeople.find((person) => person.id === doneBy[task.id]);
    return {
      ...task,
      isDone: done[task.id] ?? false,
      ...(by && done[task.id] && { detail: `${by.name} did it` }),
    };
  });

  // One star per star earned, in the colour of whoever earned it.
  const earned = [
    ...columns.flatMap((person) =>
      [...person.weekly, ...person.monthly]
        .filter((chore) => chore.isDone)
        .flatMap((chore) => Array.from({ length: chore.stars }, () => person.color)),
    ),
    ...sampleGrabs.flatMap((task) => {
      const by = samplePeople.find((person) => person.id === doneBy[task.id]);
      return by && done[task.id] === true ? Array.from({ length: task.stars }, () => by.color) : [];
    }),
  ];
  const bank = earned.slice(spent);

  const people = columns.map((person) => ({
    id: person.id,
    name: person.name,
    color: person.color,
    left: [...person.weekly, ...person.monthly].filter((chore) => !chore.isDone).length,
  }));

  return (
    <Screen
      active="/chores"
      people={people}
      header={<PageBar title="Chores · this week" actions={<SchemeToggle />} />}
    >
      <Grid columns={24} gap="md" align="stretch" flex={1}>
        <Grid.Col span={{ base: 24, lg: 17 }}>
          <SimpleGrid cols={{ base: 1, xs: 2, lg: 4 }} spacing="md" h="100%">
            {columns.map((person) => (
              <ChoreCard
                key={person.id}
                name={person.name}
                color={person.color}
                weekly={person.weekly}
                monthly={person.monthly}
                onToggle={toggle}
              />
            ))}
          </SimpleGrid>
        </Grid.Col>
        <Grid.Col span={{ base: 24, lg: 7 }}>
          <Stack gap="md" h="100%">
            <StarBank earned={bank} target={12} reward="a spin of the wheel" />
            <TaskListBlock
              kind="grabs"
              tasks={grabs}
              onToggle={(id, isDone) => {
                if (isDone) setAsking(id);
                else toggle(id, false);
              }}
            />
            <Tile label="What stars can buy" hint="The family decides together">
              <SimpleGrid cols={{ base: 1, xs: 2 }} spacing="sm">
                {sampleRewards.map((reward) => (
                  <RewardTile
                    key={reward.id}
                    title={reward.title}
                    detail={reward.detail}
                    cost={reward.cost}
                    balance={bank.length}
                    onRedeem={() => {
                      setSpent((previous) => previous + reward.cost);
                      if (reward.id === spinId) setIsWheelOpen(true);
                    }}
                  />
                ))}
              </SimpleGrid>
            </Tile>
          </Stack>
        </Grid.Col>
      </Grid>

      <Sheet
        isOpen={isWheelOpen}
        onClose={() => {
          setIsWheelOpen(false);
        }}
        title="Spin the wheel"
        aside="One spin a week"
      >
        <Stack align="center">
          <SpinWheel
            prizes={samplePrizes}
            turn={turn}
            onSpin={() => {
              setTurn((previous) => previous + 1080 + 45);
            }}
          />
        </Stack>
      </Sheet>

      <Modal
        opened={asking !== undefined}
        onClose={() => {
          setAsking(undefined);
        }}
        title="Who did it?"
        size="xl"
        centered
      >
        <FacePicker
          people={samplePeople}
          onPick={(personId) => {
            if (asking === undefined) return;
            toggle(asking, true);
            setDoneBy((previous) => ({ ...previous, [asking]: personId }));
            setAsking(undefined);
          }}
        />
      </Modal>
    </Screen>
  );
}
