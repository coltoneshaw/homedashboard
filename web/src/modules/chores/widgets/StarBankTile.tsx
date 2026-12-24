import { Box, Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { useFamily, useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { PaceBar, PersonAvatar, Text, Title, pick, tileSpan, useFitting } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { weekdayName, dayOf } from '@/lib/dates';
import type { ChoresBoard, Redemption, RewardShop, StarBank } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from '../api/useChoresBoard';
import { useRewardShop } from '../api/useRewardShop';
import { useStarBank } from '../api/useStarBank';
import { byWords } from './shop';
import classes from './StarBankTile.module.css';

interface Face {
  id: number;
  name: string;
  color: string;
}

interface BankViewProperties {
  bank: StarBank;
  shop: RewardShop;
  board: ChoresBoard;
  people: readonly Face[];
  timezone: string;
  size: TileSize;
}

/**
The cheapest reward the bank cannot yet buy, and how many the bank can, as
the server counts them.
*/
function rewardsFor(shop: RewardShop) {
  const unaffordable = shop.rewards
    .filter((each) => each.starsToGo > 0)
    .toSorted((a, b) => a.cost - b.cost);
  return {
    next: unaffordable[0],
    affordable: shop.rewards.length - unaffordable.length,
    total: shop.rewards.length,
  };
}

function enoughWords(affordable: number, total: number): string {
  if (affordable === 0) return 'Not enough for a reward yet';
  if (affordable === total) return `Enough for all ${String(total)} rewards now`;
  return `Enough for ${String(affordable)} of ${String(total)} rewards now`;
}

function weekWords(bank: StarBank): string {
  const added = `+${String(bank.addedThisWeek)} this week`;
  return bank.spentThisWeek > 0 ? `${added}, ${String(bank.spentThisWeek)} spent` : added;
}

/**
Who spent stars last and on what: "Spent Monday", "Spin the wheel, 12 ★, by Fi", "Won: Pancake dinner".
A choice that was given back is not shown.
*/
function LastSpent({
  last,
  people,
  timezone,
}: {
  last: Redemption;
  people: readonly Face[];
  timezone: string;
}) {
  const by = byWords(last, people);
  const what = last.kind === 'spin' ? 'Spin the wheel' : last.title;
  return (
    <Stack gap={0}>
      <Text tone="quiet">Spent {weekdayName(dayOf(last.at, timezone))}</Text>
      <Text kind="strong">{`${what}, ${String(last.cost)} ★${by}`}</Text>
      {last.kind === 'spin' ? <Text tone="quiet" size="sm">{`Won: ${last.title}`}</Text> : null}
    </Stack>
  );
}

/**
The family's stars at the tile's size. 1x1 says what is in the bank, what came
in and went out this week, and how far the next reward is. 2x1 adds who added
stars this week, what was spent last and how many rewards the bank can buy.
*/
function StarBankView({ bank, shop, board, people, timezone, size }: BankViewProperties) {
  const isWide = tileSpan(size).cols >= 2;
  const { next, affordable, total } = rewardsFor(shop);
  const adders = board.people
    .map((person) => ({
      face: people.find((each) => each.id === person.personId),
      stars: person.starsThisWeek ?? 0,
    }))
    .filter(
      (each): each is { face: Face; stars: number } => each.face !== undefined && each.stars > 0,
    );
  const last = shop.lastRedemption;
  const hasSpent = last !== undefined && !last.isRefunded;
  // What each column draws below its headline, most wanted first: the tile
  // shows as many as fit its height and leaves the rest out, never cut.
  const mainParts = [
    next ? (
      <Stack key="next" gap="xs">
        <PaceBar
          value={Math.min(100, Math.round((bank.balance / next.cost) * 100))}
          label={`Toward ${next.title}`}
        />
        <Text kind="strong">{`${String(next.starsToGo)} more for ${next.title}`}</Text>
      </Stack>
    ) : null,
    total > 0 ? (
      <Text key="enough" tone="quiet">
        {enoughWords(affordable, total)}
      </Text>
    ) : null,
    isWide ? null : (
      <Text key="last" tone="quiet">{`Last week +${String(board.family.starsLastWeek)}`}</Text>
    ),
  ].filter((part) => part !== null);
  const sideParts = [
    adders.length > 0 ? (
      <Stack key="faces" gap="xs">
        <Text tone="quiet">Added this week</Text>
        <Box className={pick(classes, 'faces')}>
          {adders.map(({ face, stars }) => (
            <Box key={face.id} className={pick(classes, 'face')}>
              <PersonAvatar name={face.name} color={face.color} size="md" />
              <Text kind="strong" size="sm">{`+${String(stars)}`}</Text>
            </Box>
          ))}
        </Box>
      </Stack>
    ) : null,
    hasSpent ? <LastSpent key="spent" last={last} people={people} timezone={timezone} /> : null,
    <Text key="family" tone="quiet">
      {`Last week the family added ${String(board.family.starsLastWeek)} ★`}
    </Text>,
  ].filter((part) => part !== null);
  return (
    <Box className={`${pick(classes, 'body')} ${isWide ? pick(classes, 'wide') : ''}`}>
      <Box className={pick(classes, 'column')}>
        <Stack gap="xs">
          <Group gap="sm" align="baseline" wrap="wrap">
            <Title order={1} isHeading={false}>
              {bank.balance}
            </Title>
            <Title order={3} isHeading={false}>
              {bank.balance === 1 ? 'star in the bank' : 'stars in the bank'}
            </Title>
          </Group>
          <Text kind="strong">{weekWords(bank)}</Text>
        </Stack>
        <Fitted parts={mainParts} />
      </Box>
      {isWide ? (
        <Box className={pick(classes, 'column')}>
          <Fitted parts={sideParts} />
        </Box>
      ) : null}
    </Box>
  );
}

/**
The parts that fit the room this column has left, in order; the rest are left out.
*/
function Fitted({ parts }: { parts: readonly ReactNode[] }) {
  const signature = String(parts.length);
  const { ref, shown } = useFitting<HTMLDivElement>(1, signature, false);
  return (
    <Box ref={ref} className={pick(classes, 'parts')}>
      {shown === null ? parts : parts.slice(0, shown)}
    </Box>
  );
}

/**
The family's star bank on the wall.
*/
export function StarBankTile({ size }: WidgetProperties<Record<string, never>>) {
  const bank = useStarBank();
  const shop = useRewardShop();
  const board = useChoresBoard();
  const family = useFamily();
  const { timezone } = useNow();
  return (
    <WidgetTile label="Family stars" owner="family">
      <Box className={pick(classes, 'root')}>
        <QueryState query={bank}>
          {(stars) => (
            <QueryState query={shop}>
              {(rewards) => (
                <QueryState query={board}>
                  {(chores) => (
                    <StarBankView
                      bank={stars}
                      shop={rewards}
                      board={chores}
                      people={family.people.map((each) => ({
                        id: each.id,
                        name: each.name,
                        color: each.color,
                      }))}
                      timezone={timezone}
                      size={size}
                    />
                  )}
                </QueryState>
              )}
            </QueryState>
          )}
        </QueryState>
      </Box>
    </WidgetTile>
  );
}

/**
The gallery's drawing of the tile: made-up stars, never the family's own.
*/
export function StarBankPreview() {
  return (
    <WidgetTile label="Family stars" owner="family">
      <Box className={pick(classes, 'root')}>
        <StarBankView
          bank={{
            balance: 41,
            spinCost: 20,
            starsToSpin: 0,
            addedThisWeek: 29,
            spentThisWeek: 12,
            lights: [],
          }}
          shop={{
            balance: 41,
            spinCost: 20,
            starsToSpin: 0,
            rewards: [
              {
                id: 1,
                title: 'Pick the film',
                cost: 45,
                isOnWheel: false,
                sortOrder: 1,
                starsToGo: 4,
              },
              {
                id: 2,
                title: 'Stay up late',
                cost: 10,
                isOnWheel: true,
                sortOrder: 2,
                starsToGo: 0,
              },
            ],
          }}
          board={{
            date: '2026-12-14',
            weekStart: '2026-12-14',
            weekEnd: '2026-12-20',
            monthStart: '2026-12-01',
            family: { doneSoFar: 0, dueSoFar: 0, starsThisWeek: 29, starsLastWeek: 26 },
            people: [],
            grabs: [],
            days: [],
            isMoreForParents: false,
            defaultStars: 1,
          }}
          people={[]}
          timezone="UTC"
          size="1x1"
        />
      </Box>
    </WidgetTile>
  );
}
