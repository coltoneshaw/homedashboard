import { SimpleGrid } from '@mantine/core';
import { useOpenSheet } from '@/shared/board';
import { RewardTile, Tile } from '@/shared/ds';
import { sampleRewards } from '../choresFixtures';
import { useStarBank } from '../starsStore';
import { WHEEL } from './ids';

/**
The reward that is a spin of the wheel and not a thing.
*/
const spinId = 'r-spin';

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
