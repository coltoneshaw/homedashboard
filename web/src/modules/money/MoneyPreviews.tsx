import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { qk } from '@/lib/queryKeys';
import type {
  MoneyCategoryMoney,
  MoneyBudget,
  MoneyCheckin,
  MoneyCategory,
  MoneyAccounts,
  MoneyComing,
  MoneyKid,
  MoneyMonth,
  MoneyReview,
} from '@/lib/wire';
import { useFrame, WidgetTile } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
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
import { CheckinTile } from './CheckinTile';
import { FlowTile } from './FlowTile';
import { ComingTile, WaitingTile } from './LedgerTiles';
import { BudgetTile } from './LimitsTile';
import { YearMarks } from './MoneyTiles';
import { AccountsTile } from './AccountsTile';
import { SavingsTile } from './SavingsTile';
import { SpendCalendarTile, WentTile } from './SpendTiles';
import { BudgetUsedTile, DaysLeftTile } from './UsedTiles';
import { LinkedBudgetTile } from './LinkedBudgetTile';
import { moneyKeys } from './useBudget';
import { kidMoneyKey } from './useKidMoney';

/*
The Money tiles with made-up content, for the gallery a parent adds tiles
from. Each draws the real tile against sample answers kept in a cache of its
own, so nothing is fetched and the family's own budget is never drawn.
*/

const monthOf = (index: number) => `2026-${String(index + 1).padStart(2, '0')}-01`;
const months = (values: readonly number[]): MoneyMonth[] =>
  values.map((percent, index) => ({ month: monthOf(index + 6 - values.length + 1), percent }));

const limit = (
  id: string,
  name: string,
  percent: number,
  spentCents: number,
  limitCents: number,
): MoneyCategory => ({
  id: `money.category.${id}`,
  name,
  group: 'Everyday',
  kind: 'limit',
  percent,
  months: months([70, 85, 60, 90, 75, percent]),
  amounts: { spentCents, limitCents },
});

const sampleBudget: MoneyBudget = {
  month: '2026-12-01',
  day: 14,
  days: 31,
  gone: 45,
  categories: [
    limit('groceries', 'Groceries', 82, 49_200, 60_000),
    limit('eating', 'Eating out', 64, 12_800, 20_000),
    limit('fun', 'Fun', 38, 7600, 20_000),
    limit('clothes', 'Clothes', 21, 4200, 20_000),
    limit('car', 'Car', 12, 6000, 50_000),
  ],
  groups: [],
  total: {
    id: 'money.budget',
    name: 'The whole budget',
    percent: 48,
    months: months([70, 85, 60, 90, 75, 48]),
    amounts: { spentCents: 79_800, limitCents: 170_000 },
  },
  flow: {
    inOutPercent: 82,
    months: [
      { month: monthOf(0), inOutPercent: 96 },
      { month: monthOf(1), inOutPercent: 88 },
      { month: monthOf(2), inOutPercent: 104 },
      { month: monthOf(3), inOutPercent: 91 },
      { month: monthOf(4), inOutPercent: 85 },
      { month: monthOf(5), inOutPercent: 82 },
    ],
  },
  spending: Array.from({ length: 14 }, (_, index) => {
    const level = (index * 3) % 5;
    return {
      day: index + 1,
      percent: level * 25,
      level,
      spentCents: level * 2500,
    };
  }),
  savings: [40, 48, 55, 62, 70, 78].map((ofHighest, index) => ({
    month: monthOf(index + 6 - 5),
    ofHighest,
    ofTarget: 20 + index * 8,
    savedCents: ofHighest * 4000,
    targetCents: 400_000,
  })),
  went: [
    { id: 'money.category.groceries', name: 'Groceries', percent: 40, lastMonthPercent: 35 },
    { id: 'money.category.eating', name: 'Eating out', percent: 25, lastMonthPercent: 30 },
    { id: 'money.category.fun', name: 'Fun', percent: 20, lastMonthPercent: 20 },
    { id: 'money.category.clothes', name: 'Clothes', percent: 15, lastMonthPercent: 15 },
  ],
  goals: [],
  biggestDays: [],
  // Only the fact these sample days bear out: their second week came to more than their first.
  spendingFacts: [{ label: 'week', words: 'Busier than last week' }],
  isMoreForParents: false,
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
    { id: 'money.category.trip', name: 'Family trip', percent: 62, words: 'Getting there' },
    { id: 'money.category.tv', name: 'New TV', percent: 90, words: 'Almost there' },
  ],
  gone: 45,
  daysLeft: 17,
};

/**
Draws its children against the sample answers, in a cache of their own.
*/
const sampleReview: MoneyReview = {
  unapproved: 6,
  uncategorized: 2,
  app: 'Budget app',
  link: 'https://budget.example',
  linkLabel: 'Open the budget',
  isMoreForParents: false,
};

const sampleComing: MoneyComing = {
  until: '2026-12-27',
  isMoreForParents: false,
  items: [
    {
      id: 'a',
      payee: 'Water company',
      on: '2026-12-15',
      category: 'Bills',
      every: 'monthly',
      isIncome: false,
    },
    {
      id: 'b',
      payee: 'Pay day',
      on: '2026-12-18',
      category: '',
      every: 'twice_a_month',
      isIncome: true,
    },
    {
      id: 'c',
      payee: 'Internet',
      on: '2026-12-20',
      category: 'Bills',
      every: 'monthly',
      isIncome: false,
    },
    {
      id: 'd',
      payee: 'Swim club',
      on: '2026-12-22',
      category: 'Kids',
      every: 'monthly',
      isIncome: false,
    },
  ],
};

const sampleAccounts: MoneyAccounts = {
  isMoreForParents: false,
  accounts: [
    {
      ref: 'a-checking',
      name: 'Checking',
      kind: 'checking',
      isOwed: false,
      onBudget: true,
      balanceCents: 482_000,
    },
    {
      ref: 'a-savings',
      name: 'Savings',
      kind: 'savings',
      isOwed: false,
      onBudget: true,
      balanceCents: 910_000,
    },
    {
      ref: 'a-travel',
      name: 'Travel fund',
      kind: 'savings',
      isOwed: false,
      onBudget: false,
      balanceCents: 160_000,
    },
    {
      ref: 'a-card',
      name: 'Credit card',
      kind: 'credit_card',
      isOwed: true,
      onBudget: true,
      balanceCents: 64_000,
    },
  ],
};

const sampleCheckin: MoneyCheckin = {
  month: '2026-11',
  steps: ['goals', 'budget', 'savings', 'waiting'],
  notes: [],
  last: [],
  finished: false,
  readOnly: false,
  due: true,
};

const sampleCategory: MoneyCategoryMoney = {
  id: 'money.category.sample',
  name: "Kids' rooms",
  kind: 'limit',
  leftCents: 41_500,
  spentCents: 18_500,
  limitCents: 60_000,
};

function Sampled({ children }: { children: ReactNode }) {
  const [client] = useState(() => {
    const own = new QueryClient({
      // Never asks the server: not on mount, though the session is never fresh.
      defaultOptions: {
        queries: { staleTime: Infinity, refetchOnMount: false, retry: false },
      },
    });
    own.setQueryData(moneyKeys.sub('budget'), sampleBudget);
    own.setQueryData(moneyKeys.sub('review'), sampleReview);
    own.setQueryData(moneyKeys.sub('coming'), sampleComing);
    own.setQueryData(moneyKeys.sub('checkin'), sampleCheckin);
    own.setQueryData(moneyKeys.sub('accounts'), sampleAccounts);
    own.setQueryData(moneyKeys.detail('sample'), sampleCategory);
    // The gallery reads with nobody signed in and no board owner.
    own.setQueryData(kidMoneyKey(0, 0), sampleKid);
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
The size the gallery draws a tile at.
*/
function useSize(): TileSize {
  return useFrame()?.placement.size ?? '2x1';
}

export function BudgetUsedPreview() {
  const size = useSize();
  return (
    <Sampled>
      <BudgetUsedTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function FlowPreview() {
  const size = useSize();
  return (
    <Sampled>
      <FlowTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function WaitingPreview() {
  const size = useSize();
  return (
    <Sampled>
      <WaitingTile size={size} />
    </Sampled>
  );
}
export function CheckinPreview() {
  return (
    <Sampled>
      <CheckinTile />
    </Sampled>
  );
}
export function ComingPreview() {
  return (
    <Sampled>
      <ComingTile />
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
export function LinkedBudgetPreview() {
  const size = useSize();
  return (
    <Sampled>
      <LinkedBudgetTile settings={{ ref: 'sample' }} size={size} />
    </Sampled>
  );
}
export function BudgetPreview() {
  const size = useSize();
  return (
    <Sampled>
      <BudgetTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function SpendCalendarPreview() {
  const size = useSize();
  return (
    <Sampled>
      <SpendCalendarTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function WentPreview() {
  const size = useSize();
  return (
    <Sampled>
      <WentTile settings={undefined} size={size} />
    </Sampled>
  );
}
export function AccountsPreview() {
  const size = useSize();
  return (
    <Sampled>
      <AccountsTile settings={{ shown: [] }} size={size} />
    </Sampled>
  );
}
export function SavingsPreview() {
  const size = useSize();
  return (
    <Sampled>
      <SavingsTile settings={undefined} size={size} />
    </Sampled>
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

/**
The year tile follows a limit a parent picks, so the gallery draws it with six sample months.
*/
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
