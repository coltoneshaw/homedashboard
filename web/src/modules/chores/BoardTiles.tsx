import { SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { useOpenSheet } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import { ChoreCard, RewardTile, Sheet, SpinWheel, StarBank, Tile } from '@/shared/ds';
import { samplePrizes, sampleRewards } from './choresFixtures';
import { useChores } from './choresStore';
import { useStarBank } from './starsStore';

/**
The id the wheel's sheet goes by.
*/
const WHEEL = 'chores.wheel';

/**
The reward that is a spin of the wheel and not a thing.
*/
const spinId = 'r-spin';

/**
How many stars a spin of the wheel takes.
*/
const spinTarget = 12;

/**
One person's jobs on a board, in their colour: this week's, then this month's.
*/
export function PersonJobsTile({ settings }: WidgetProperties<{ personId: number }>) {
  const { people, toggle } = useChores();
  const person = people.find((candidate) => candidate.id === settings.personId);
  if (!person) return null;
  return (
    <ChoreCard
      name={person.name}
      color={person.color}
      weekly={person.weekly}
      monthly={person.monthly}
      onToggle={toggle}
    />
  );
}

/**
The family's stars and how many more a spin takes.
*/
export function StarBankTile() {
  const { bank } = useStarBank();
  return <StarBank earned={bank} target={spinTarget} reward="a spin of the wheel" />;
}

/**
What the family's stars can buy. Buying a spin opens the wheel.
*/
export function RewardsTile() {
  const { bank, spend } = useStarBank();
  const { open } = useOpenSheet();
  return (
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
              spend(reward.cost);
              if (reward.id === spinId) open(WHEEL);
            }}
          />
        ))}
      </SimpleGrid>
    </Tile>
  );
}

/**
The spin wheel, full screen.
*/
export function WheelSheet({ subject, onClose }: SheetProperties) {
  const [turn, setTurn] = useState(0);
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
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
  );
}
