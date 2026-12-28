import { Box, Group, Stack } from '@mantine/core';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { BigNumber, FitList, flowColour, pick, seriesColour, Text } from '@/shared/ds';
import type { MoneyAccount } from '@/lib/wire';
import { Cents, formatCents } from './amounts';
import classes from './Money.module.css';
import { useAccounts } from './useAccounts';
import { shownOf } from './accountsSettings';
import type { AccountsSettings } from './accountsSettings';

const MINUS = '\u{2212}';

const KIND_WORDS: Record<MoneyAccount['kind'], string> = {
  checking: 'Checking',
  savings: 'Savings',
  cash: 'Cash',
  credit_card: 'Credit card',
  line_of_credit: 'Line of credit',
  mortgage: 'Mortgage',
  loan: 'Loan',
  investment: 'Investment',
  other_asset: 'Other asset',
  other_liability: 'Other debt',
};

/**
What one account is worth to the net figure: held money counts up, owed money down.
*/
function signed(account: MoneyAccount): number {
  const cents = account.balanceCents ?? 0;
  return account.isOwed ? -Math.abs(cents) : cents;
}

/**
The color of an account's dot and slice: owed money is the out color, held money takes the wall's two series colors in turn so neighbors differ.
*/
function toneOf(account: MoneyAccount, held: number): { background: string } {
  if (account.isOwed) return { background: flowColour.out };
  return { background: held % 2 === 0 ? seriesColour.spent : seriesColour.saved };
}

/**
How many held accounts come before this one, which sets its color.
*/
function heldBefore(accounts: MoneyAccount[], index: number): number {
  return accounts.slice(0, index).filter((account) => !account.isOwed).length;
}

function Slice({ account, held }: { account: MoneyAccount; held: number }) {
  return <Box className={pick(classes, 'accountDot')} style={toneOf(account, held)} />;
}

/**
The account's kind, left out when its name already says it ("Savings" called Savings).
*/
function kindBeside(account: MoneyAccount): string {
  const kind = KIND_WORDS[account.kind];
  return account.name.toLowerCase().includes(kind.toLowerCase()) ? '' : kind;
}

function ParentRow({ account, held }: { account: MoneyAccount; held: number }) {
  return (
    <Box className={pick(classes, 'accountLine')}>
      <Slice account={account} held={held} />
      <Text size="sm" truncate>
        {account.name}
      </Text>
      <Text size="xs" tone="quiet" truncate>
        {kindBeside(account)}
      </Text>
      {account.balanceCents === undefined ? null : (
        <Text size="sm" {...(account.isOwed ? { tone: 'attention' as const } : {})}>
          {account.isOwed ? MINUS : ''}
          <Cents cents={Math.abs(account.balanceCents)} />
        </Text>
      )}
    </Box>
  );
}

function ReaderRow({ account }: { account: MoneyAccount }) {
  return (
    <Group gap="xs" wrap="nowrap" justify="space-between" className={pick(classes, 'accountRow')}>
      <Text size="sm" truncate>
        {account.name}
      </Text>
      <Text size="xs" tone="quiet">
        {KIND_WORDS[account.kind]}
      </Text>
    </Group>
  );
}

/**
Every open account: for a parent the net figure, a bar of what each holds or owes and the balances; for anyone else only names and kinds, with a line saying more is kept for parents and never how much.
*/
export function AccountsTile({ settings }: WidgetProperties<AccountsSettings>) {
  const accounts = useAccounts();
  return (
    <WidgetTile
      label="Accounts"
      owner="family"
      isLight
      query={accounts}
      isEmpty={(data) => data.accounts.length === 0 && !data.isMoreForParents}
      emptyTitle="No accounts"
      emptyDetail="The budget app has no open accounts."
    >
      {(all) => {
        const data = { ...all, accounts: shownOf(all.accounts, settings.shown) };
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
        const isParent = data.accounts.some((account) => account.balanceCents !== undefined);
        if (!isParent) {
          return (
            <Stack gap="xs" flex={1} mih={0}>
              <FitList
                label="Accounts"
                noun="accounts"
                items={data.accounts}
                keyOf={(account) => account.ref}
                isTight
                isSpread
              >
                {(account) => <ReaderRow account={account} />}
              </FitList>
              {more}
            </Stack>
          );
        }
        const net = data.accounts.reduce((sum, account) => sum + signed(account), 0);
        const total = data.accounts.reduce((sum, account) => sum + Math.abs(signed(account)), 0);
        const bar = (
          <Box
            className={pick(classes, 'accountBar')}
            role="img"
            aria-label="Share of each account"
          >
            {data.accounts.map((account, index) => (
              <Box
                key={account.ref}
                className={pick(classes, 'accountSlice')}
                style={{
                  ...toneOf(account, heldBefore(data.accounts, index)),
                  flexGrow: total === 0 ? 1 : Math.abs(signed(account)),
                }}
              />
            ))}
          </Box>
        );
        const list = (
          <FitList
            label="Accounts"
            noun="accounts"
            items={data.accounts.map((account, index) => ({
              account,
              held: heldBefore(data.accounts, index),
            }))}
            keyOf={(item) => item.account.ref}
            isTight
          >
            {(item) => <ParentRow account={item.account} held={item.held} />}
          </FitList>
        );
        return (
          <Stack gap="sm" flex={1} mih={0}>
            <Group gap="md" wrap="nowrap" align="center">
              <BigNumber
                layout="beside"
                big={`${net < 0 ? MINUS : ''}${formatCents(Math.abs(net))}`}
                small="net"
                isCompact
              />
              <Box flex={1}>{bar}</Box>
            </Group>
            {list}
            {more}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
