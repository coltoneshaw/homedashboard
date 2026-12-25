import { Stack } from '@mantine/core';
import { useReducedMotion } from '@mantine/hooks';
import { useEffect, useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import type { RewardShop } from '@/lib/wire';
import { Notice, Sheet, SpinWheel, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useRewardShop } from '../api/useRewardShop';
import { BoughtLine } from './BoughtLine';
import { turnTo } from './shop';
import { useRewardChoice } from './useRewardChoice';

/**
The longest a turn runs (the wheel's transition is 4s): past it the prize shows
even if the screen never said the wheel stopped.
*/
const LONGEST_TURN_MS = 5000;

function Wheel({ shop }: { shop: RewardShop }) {
  const prizes = shop.rewards.filter((reward) => reward.isOnWheel);
  const [turn, setTurn] = useState(0);
  // The spin whose prize is held back until the wheel comes to rest.
  const [turning, setTurning] = useState<number>();
  const isCalm = useReducedMotion();
  const choice = useRewardChoice((result) => {
    // The server picked the prize; the wheel only shows where it landed.
    const index = prizes.findIndex((prize) => prize.id === result.redemption.rewardId);
    if (index === -1) return;
    if (!isCalm) setTurning(result.redemption.id);
    setTurn((from) => turnTo(from, index, prizes.length));
  });
  useEffect(() => {
    if (turning === undefined) return;
    const timer = setTimeout(() => {
      setTurning(undefined);
    }, LONGEST_TURN_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [turning]);
  if (prizes.length === 0) {
    return <Notice kind="empty" title="Nothing is on the wheel yet" />;
  }
  const last = shop.lastRedemption;
  return (
    <Stack align="center" gap="md">
      <Text kind="strong">{`${String(shop.spinCost)} ★ a spin, ${String(shop.balance)} ★ to spend`}</Text>
      <SpinWheel
        prizes={prizes.map((prize) => prize.title)}
        turn={turn}
        isSpinning={turning !== undefined}
        onLanded={() => {
          setTurning(undefined);
        }}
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
      {last?.kind === 'spin' && last.id !== turning ? <BoughtLine last={last} /> : null}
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
