import { Box, Stack } from '@mantine/core';
import { useState } from 'react';
import { OffBoard, useFamily, useNow, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  Dialog,
  FitList,
  PaceBar,
  RewardTile,
  Text,
  Title,
  pick,
  tileSpan,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import type { RewardGot, RewardShop } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { useRewardShop } from '../api/useRewardShop';
import { BoughtLine } from './BoughtLine';
import { WHEEL } from './ids';
import { agoWords, isUndoable } from './shop';
import { useRewardChoice } from './useRewardChoice';
import classes from './RewardsTile.module.css';

/**
One thing on offer, a reward or the spin, with what the server says it still needs.
*/
interface Offer {
  key: string;
  title: string;
  detail?: string;
  cost: number;
  starsToGo: number;
  lastGot?: RewardGot;
  get: () => void;
}

interface ShopViewProperties {
  shop: RewardShop;
  size: TileSize;
  people: readonly { id: number; name: string }[];
  today: string;
  timezone: string;
  at: number;
  onBuy: (offer: { rewardId: number; title: string; cost: number }) => void;
  onSpin: () => void;
  /**
  Opens the whole shop, when the tile shows only some of it.
  */
  onMore: () => void;
}

function offersOf(
  shop: RewardShop,
  { onBuy, onSpin }: Pick<ShopViewProperties, 'onBuy' | 'onSpin'>,
) {
  const offers: Offer[] = shop.rewards.map((reward) => ({
    key: String(reward.id),
    title: reward.title,
    ...(reward.detail && { detail: reward.detail }),
    cost: reward.cost,
    starsToGo: reward.starsToGo,
    ...(reward.lastGot && { lastGot: reward.lastGot }),
    get: () => {
      onBuy({ rewardId: reward.id, title: reward.title, cost: reward.cost });
    },
  }));
  if (shop.rewards.some((reward) => reward.isOnWheel)) {
    offers.push({
      key: 'spin',
      title: 'Spin the wheel',
      cost: shop.spinCost,
      starsToGo: shop.starsToSpin,
      ...(shop.spinLastGot && { lastGot: shop.spinLastGot }),
      get: onSpin,
    });
  }
  return offers;
}

/**
"Last got Friday, Jo chose", or "Never got yet".
*/
function lastGotWords(
  got: RewardGot | undefined,
  people: ShopViewProperties['people'],
  today: string,
  timezone: string,
): string {
  if (got === undefined) return 'Never got yet';
  const who = people.find((person) => person.id === got.personId)?.name;
  const when = `Last got ${agoWords(got.at, today, timezone)}`;
  return who ? `${when}, ${who} chose` : when;
}

/**
One offer as a row: its name, its cost, and Get it or how many more stars.
*/
function OfferRow({ offer, isDense = false }: { offer: Offer; isDense?: boolean }) {
  return (
    <Box className={`${pick(classes, 'row')} ${isDense ? pick(classes, 'dense') : ''}`}>
      <Text kind="strong" truncate>
        {offer.title}
      </Text>
      <Badge tone="family">{`${String(offer.cost)} ★`}</Badge>
      <Box className={pick(classes, 'end')}>
        {offer.starsToGo > 0 ? (
          <Text tone="quiet" size="sm">{`${String(offer.starsToGo)} more ★`}</Text>
        ) : (
          <Button
            kind="family"
            size="compact-md"
            onClick={offer.get}
            aria-label={`Get it: ${offer.title}`}
          >
            Get it
          </Button>
        )}
      </Box>
    </Box>
  );
}

/**
The shop at the tile's size. 1x1 says how many the bank can get now and the
one being saved for. 2x1 lists each with its cost and Get it or how many more
stars. 2x2 adds what each is, when it was last got and by whom, and the last
choice. Every count of stars is the server's.
*/
function ShopView(properties: ShopViewProperties) {
  const { shop, size, people, today, timezone, at } = properties;
  const { cols, rows } = tileSpan(size);
  const offers = offersOf(shop, properties);
  if (offers.length === 0) {
    return <Text tone="quiet">No rewards yet</Text>;
  }
  if (cols < 2) {
    const ready = offers.filter((offer) => offer.starsToGo === 0).length;
    const saving = offers
      .filter((offer) => offer.starsToGo > 0)
      .toSorted((a, b) => a.cost - b.cost)[0];
    return (
      <Box className={pick(classes, 'root')}>
        <Stack gap={0}>
          <Title
            order={1}
            isHeading={false}
          >{`${String(ready)} of ${String(offers.length)}`}</Title>
          <Text>you can get now</Text>
        </Stack>
        {saving ? (
          <Stack gap="xs" className={pick(classes, 'saving')}>
            <Text tone="quiet">Saving for</Text>
            <Text kind="strong">{`${saving.title}, ${String(saving.cost)} ★`}</Text>
            <PaceBar
              value={Math.min(100, Math.round((shop.balance / saving.cost) * 100))}
              label={`Toward ${saving.title}`}
            />
            <Text tone="quiet" size="sm">{`${String(saving.starsToGo)} more ★`}</Text>
          </Stack>
        ) : null}
      </Box>
    );
  }

  const last = shop.lastRedemption;
  if (rows < 2) {
    // Short of room, the last choice shows only while it can still be taken back.
    const isRecent = last !== undefined && isUndoable(last, at);
    return (
      <Box className={pick(classes, 'root')}>
        <FitList
          label="Rewards"
          noun="rewards"
          items={offers}
          keyOf={(offer) => offer.key}
          onMore={properties.onMore}
          signature={offers.map((offer) => offer.starsToGo).join(',')}
          levels={2}
        >
          {(offer, level) => <OfferRow offer={offer} isDense={level === 1} />}
        </FitList>
        {isRecent ? <BoughtLine last={last} /> : null}
      </Box>
    );
  }

  return (
    <Box className={pick(classes, 'root')}>
      <FitList
        label="Rewards"
        noun="rewards"
        items={offers}
        keyOf={(offer) => offer.key}
        onMore={properties.onMore}
        isCards
        levels={2}
        signature={offers
          .map(
            (offer) =>
              `${String(offer.starsToGo)}:${lastGotWords(offer.lastGot, people, today, timezone)}`,
          )
          .join(',')}
      >
        {(offer, level) => (
          <RewardTile
            isCompact={level === 1}
            title={offer.title}
            {...(offer.detail ? { detail: offer.detail } : {})}
            cost={offer.cost}
            starsToGo={offer.starsToGo}
            lastGot={lastGotWords(offer.lastGot, people, today, timezone)}
            onRedeem={offer.get}
          />
        )}
      </FitList>
      {last ? <BoughtLine last={last} /> : null}
    </Box>
  );
}

/**
What the family's stars can buy, from the server's shop. Get it asks first and
spends the family's bank; the spin opens the wheel.
*/
export function RewardsTile({ size }: WidgetProperties<Record<string, never>>) {
  const shop = useRewardShop();
  const family = useFamily();
  const { today, timezone, at } = useNow();
  const { open } = useOpenSheet();
  const choice = useRewardChoice();
  const [isAllShown, setIsAllShown] = useState(false);
  const balance = shop.data?.balance;
  const onBuy = (offer: { rewardId: number; title: string; cost: number }) => {
    choice.choose({ kind: 'buy', ...offer });
  };
  const onSpin = () => {
    open(WHEEL);
  };
  return (
    <WidgetTile
      label="What stars can buy"
      owner="family"
      {...(balance === undefined
        ? {}
        : { status: <Text tone="quiet" size="sm">{`${String(balance)} ★ to spend`}</Text> })}
    >
      <QueryState query={shop}>
        {(answer) => (
          <ShopView
            shop={answer}
            size={size}
            people={family.people}
            today={today}
            timezone={timezone}
            at={at}
            onBuy={onBuy}
            onSpin={onSpin}
            onMore={() => {
              setIsAllShown(true);
            }}
          />
        )}
      </QueryState>
      <OffBoard>
        {choice.dialogs}
        <Dialog
          opened={isAllShown}
          onClose={() => {
            setIsAllShown(false);
          }}
          title="What stars can buy"
        >
          {shop.data
            ? offersOf(shop.data, {
                // Choosing one closes the shop: the choice asks over the wall, not over this.
                onBuy: (offer) => {
                  setIsAllShown(false);
                  onBuy(offer);
                },
                onSpin: () => {
                  setIsAllShown(false);
                  onSpin();
                },
              }).map((offer) => <OfferRow key={offer.key} offer={offer} />)
            : null}
        </Dialog>
      </OffBoard>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile: made-up rewards, never the family's own.
*/
export function RewardsPreview() {
  return (
    <WidgetTile
      label="What stars can buy"
      owner="family"
      status={
        <Text tone="quiet" size="sm">
          41 ★ to spend
        </Text>
      }
    >
      <ShopView
        shop={{
          balance: 41,
          spinCost: 12,
          starsToSpin: 0,
          rewards: [
            {
              id: 1,
              title: 'Pick the movie',
              cost: 6,
              isOnWheel: true,
              sortOrder: 1,
              starsToGo: 0,
            },
            { id: 2, title: 'Stay up late', cost: 8, isOnWheel: true, sortOrder: 2, starsToGo: 0 },
            {
              id: 3,
              title: 'Trip to the zoo',
              cost: 45,
              isOnWheel: false,
              sortOrder: 3,
              starsToGo: 4,
            },
          ],
        }}
        size="2x1"
        people={[]}
        today="2026-12-14"
        timezone="UTC"
        at={0}
        onBuy={() => undefined}
        onSpin={() => undefined}
        onMore={() => undefined}
      />
    </WidgetTile>
  );
}
