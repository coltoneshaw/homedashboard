import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import type { RewardShop } from '@/lib/wire';
import { Sheet, SpinWheel, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useRewardShop } from '../api/useRewardShop';
import { BoughtLine } from './BoughtLine';
import { turnTo } from './shop';
import { useRewardChoice } from './useRewardChoice';

function Wheel({ shop }: { shop: RewardShop }) {
  const prizes = shop.rewards.filter((reward) => reward.isOnWheel);
  const [turn, setTurn] = useState(0);
  const choice = useRewardChoice((result) => {
    // The server picked the prize; the wheel only shows where it landed.
    const index = prizes.findIndex((prize) => prize.id === result.redemption.rewardId);
    if (index !== -1) setTurn((from) => turnTo(from, index, prizes.length));
  });
  if (prizes.length === 0) {
    return <Text tone="quiet">Nothing is on the wheel yet.</Text>;
  }
  const last = shop.lastRedemption;
  return (
    <Stack align="center" gap="md">
      <Text kind="strong">{`${String(shop.spinCost)} ★ a spin, ${String(shop.balance)} ★ to spend`}</Text>
      <SpinWheel
        prizes={prizes.map((prize) => prize.title)}
        turn={turn}
        {...(shop.starsToSpin === 0
          ? {
              onSpin: () => {
                choice.choose({ kind: 'spin', cost: shop.spinCost });
              },
            }
          : {})}
      />
      {shop.starsToSpin > 0 ? (
        <Text tone="quiet">{`${String(shop.starsToSpin)} more ★ to spin`}</Text>
      ) : null}
      {last?.kind === 'spin' ? <BoughtLine last={last} /> : null}
      {choice.dialogs}
    </Stack>
  );
}

/**
The spin wheel, full screen. The server picks the prize; the wheel turns to it.
*/
export function WheelSheet({ subject, onClose }: SheetProperties) {
  const shop = useRewardShop();
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Spin the wheel">
      <QueryState query={shop}>{(answer) => <Wheel shop={answer} />}</QueryState>
    </Sheet>
  );
}
