import { Box, Group, Stack } from '@mantine/core';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, flowColour, pick, seriesColour, Text } from '@/shared/ds';
import type { MoneyAccount } from '@/lib/wire';
import { Cents } from './amounts';
import classes from './Money.module.css';
import { useAccounts } from './useAccounts';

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

function ParentRow({ account, held }: { account: MoneyAccount; held: number }) {
  return (
    <Group gap="xs" wrap="nowrap" justify="space-between" className={pick(classes, 'accountRow')}>
      <Group gap="xs" wrap="nowrap" miw={0}>
        <Slice account={account} held={held} />
        <Text size="sm" truncate>
          {account.name}
        </Text>
      </Group>
      {account.balanceCents === undefined ? null : (
        <Text size="sm" {...(account.isOwed ? { tone: 'attention' as const } : {})}>
          {account.isOwed ? MINUS : ''}
          <Cents cents={Math.abs(account.balanceCents)} />
        </Text>
      )}
    </Group>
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
export function AccountsTile({ size }: WidgetProperties<unknown>) {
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
      {(data) => {
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
        const isParent = data.accounts.some((account) => account.balanceCents !== undefined);
        if (!isParent) {
          return (
            <Stack gap="xs" flex={1} mih={0}>
              <FitList
                label="Accounts"
                noun="accounts"
                items={data.accounts}
                keyOf={(account) => `${data.accounts.indexOf(account)}-${account.name}`}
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
                key={`${index}-${account.name}`}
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
            keyOf={(item) => `${data.accounts.indexOf(item.account)}-${item.account.name}`}
            isTight
            isSpread
          >
            {(item) => <ParentRow account={item.account} held={item.held} />}
          </FitList>
        );
        return (
          <Stack gap="sm" flex={1} mih={0}>
            <Group gap="md" align="stretch" wrap="nowrap" flex={1} mih={0}>
              <Stack gap="sm" justify="center" flex={1}>
                <Group gap="sm" align="baseline" wrap="nowrap">
                  <Box className={pick(classes, 'big')} mod={{ compact: size === '2x1' }}>
                    {net < 0 ? MINUS : ''}
                    <Cents cents={Math.abs(net)} />
                  </Box>
                  <Text kind="strong" size="md">
                    net
                  </Text>
                </Group>
                {bar}
              </Stack>
              {size === '2x1' ? (
                <Stack flex={1} justify="center" gap="xs">
                  <Text size="sm" tone="quiet">
                    {data.accounts.length} {data.accounts.length === 1 ? 'account' : 'accounts'}
                  </Text>
                  {more}
                </Stack>
              ) : null}
            </Group>
            {size === '2x1' ? null : list}
            {size === '2x1' ? null : more}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
