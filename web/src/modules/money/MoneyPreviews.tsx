import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { qk } from '@/lib/queryKeys';
import { useFrame, WidgetTile } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import type { MoneyBudget, MoneyKid } from '@/lib/wire';
import { moneyKeys } from './useBudget';
import {
  KidBuysTile,
  KidClimbTile,
  KidDaysLeftTile,
  KidFamilyGoalsTile,
  KidGoalTile,
  KidKeptTile,
  KidLastTile,
  KidSpendingTile,
  KidStreakTile,
} from './KidMoneyTiles';
import {
  BudgetTile,
  BudgetUsedTile,
  DaysLeftTile,
  SavingsTile,
  SpendCalendarTile,
  WentTile,
  YearMarks,
} from './MoneyTiles';

/*
The Money tiles with made-up content, for the gallery a parent adds tiles
from. Each draws the real tile against sample answers kept in a cache of its
own, so nothing is fetched and the family's own budget is never drawn. The
samples carry shares only, never an amount.
*/

const month = (percent: number, label: string) => ({ month: label, percent });
const months = (values: readonly number[]) =>
  values.map((value, index) => month(value, `2026-${String(index + 1).padStart(2, '0')}-01`));

const sampleBudget: MoneyBudget = {
  month: '2026-12-01',
  day: 14,
  days: 31,
  gone: 45,
  categories: [
    { id: 'a', name: 'Groceries', group: 'Everyday', kind: 'limit', percent: 82, months: [] },
    { id: 'b', name: 'Eating out', group: 'Everyday', kind: 'limit', percent: 64, months: [] },
    { id: 'c', name: 'Fun', group: 'Treats', kind: 'limit', percent: 38, months: [] },
    { id: 'd', name: 'Clothes', group: 'Treats', kind: 'limit', percent: 21, months: [] },
    { id: 'e', name: 'Car', group: 'Everyday', kind: 'limit', percent: 12, months: [] },
  ],
  groups: [],
  total: { id: 'total', name: 'Everything', percent: 48, months: [] },
  spending: Array.from({ length: 14 }, (_, index) => ({
    day: index + 1,
    percent: ((index * 37) % 100) + 1,
    level: (index * 3) % 5,
  })),
  savings: [40, 48, 55, 62, 70, 78].map((ofHighest, index) => ({
    month: `2026-0${index + 7}-01`,
    ofHighest,
    ofTarget: 20 + index * 8,
  })),
  went: [
    { id: 'a', name: 'Groceries', percent: 40 },
    { id: 'b', name: 'Eating out', percent: 25 },
    { id: 'c', name: 'Fun', percent: 20 },
    { id: 'd', name: 'Clothes', percent: 15 },
  ],
};

const sampleKid: MoneyKid = {
  goal: {
    name: 'New bike',
    percent: 55,
    pace: 50,
    words: 'On track',
    doneBy: '2027-03-01',
    climb: months([10, 20, 30, 40, 48, 55]),
    streak: 4,
    lastSix: [true, true, false, true, true, true],
  },
  spending: {
    left: 60,
    words: 'Some left',
    buysThisWeek: 3,
    buysByDay: [0, 1, 0, 2, 0, 0, 0],
    keptByMonth: months([70, 45, 60, 35, 55, 40]),
  },
  family: [
    { id: 'trip', name: 'Family trip', percent: 62, words: 'Getting there' },
    { id: 'tv', name: 'New TV', percent: 90, words: 'Almost there' },
  ],
  gone: 45,
  daysLeft: 17,
};

/**
Draws its children against sample answers in a cache of their own.
*/
function Sampled({ children }: { children: ReactNode }) {
  const [client] = useState(() => {
    const own = new QueryClient({
      defaultOptions: { queries: { staleTime: Infinity, retry: false } },
    });
    own.setQueryData(moneyKeys.sub('budget'), sampleBudget);
    own.setQueryData(moneyKeys.sub('kid'), sampleKid);
    own.setQueryData(qk.people.list(), { people: [] });
    own.setQueryData(qk.session.all(), {
      authenticated: false,
      kind: 'none',
      isLocked: false,
      canAdmin: false,
      serverTime: '2026-12-14T10:00:00Z',
      clockFrozen: true,
      timezone: 'America/New_York',
      layoutMode: 'auto',
      colorScheme: 'auto',
      publicUrl: '',
    });
    return own;
  });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

/**
The size the gallery draws the tile at; the default size where nothing says.
*/
function useSize(): TileSize {
  return useFrame()?.placement.size ?? '2x2';
}

export function BudgetPreview() {
  const size = useSize();
  return (
    <Sampled>
      <BudgetTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function BudgetUsedPreview() {
  return (
    <Sampled>
      <BudgetUsedTile />
    </Sampled>
  );
}
export function DaysLeftPreview() {
  return (
    <Sampled>
      <DaysLeftTile />
    </Sampled>
  );
}
export function SpendCalendarPreview() {
  return (
    <Sampled>
      <SpendCalendarTile />
    </Sampled>
  );
}
export function WentPreview() {
  return (
    <Sampled>
      <WentTile />
    </Sampled>
  );
}
export function SavingsPreview() {
  return (
    <Sampled>
      <SavingsTile />
    </Sampled>
  );
}
export function YearPreview() {
  return (
    <WidgetTile label="How the year is going" hint="Eating out">
      <YearMarks
        name="Eating out"
        months={[
          { label: 'January', value: 80 },
          { label: 'February', value: 95 },
          { label: 'March', value: 110 },
          { label: 'April', value: 90 },
          { label: 'May', value: 70 },
          { label: 'June', value: 60 },
        ]}
      />
    </WidgetTile>
  );
}

export function KidGoalPreview() {
  const size = useSize();
  return (
    <Sampled>
      <KidGoalTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function KidSpendingPreview() {
  return (
    <Sampled>
      <KidSpendingTile />
    </Sampled>
  );
}
export function KidStreakPreview() {
  return (
    <Sampled>
      <KidStreakTile />
    </Sampled>
  );
}
export function KidDaysPreview() {
  return (
    <Sampled>
      <KidDaysLeftTile />
    </Sampled>
  );
}
export function KidClimbPreview() {
  return (
    <Sampled>
      <KidClimbTile />
    </Sampled>
  );
}
export function KidKeptPreview() {
  return (
    <Sampled>
      <KidKeptTile />
    </Sampled>
  );
}
export function KidFamilyPreview() {
  return (
    <Sampled>
      <KidFamilyGoalsTile />
    </Sampled>
  );
}
export function KidBuysPreview() {
  return (
    <Sampled>
      <KidBuysTile />
    </Sampled>
  );
}
export function KidLastPreview() {
  return (
    <Sampled>
      <KidLastTile />
    </Sampled>
  );
}
