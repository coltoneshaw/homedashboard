import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import type { TileSize } from '@/shared/ds';
import {
  Figure,
  FitList,
  Notice,
  Panel,
  pick,
  Sheet,
  Text,
  TextLink,
  BigNumber,
} from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import type { MoneyComing, MoneyComingItem, MoneyWaitingItem } from '@/lib/wire';
import { Cents, formatCents } from './amounts';
import classes from './Money.module.css';
import { useComing, useReview } from './useLedger';

/**
Why a transaction waits, in words: "No category", "Not approved", "Bill went up from $65". A bill with no old amount to name says only that it changed.
*/
function reasonWords(item: MoneyWaitingItem): string {
  if (item.reason === 'uncategorized') return 'No category';
  if (item.reason === 'unapproved') return 'Not approved';
  const { amountCents: now, previousAmountCents: before } = item;
  if (now === undefined || before === undefined) return 'Bill changed';
  return `Bill went ${now >= before ? 'up' : 'down'} from ${formatCents(before)}`;
}

function WaitingRow({
  item,
  size = 'sm',
  className = 'waiting',
}: {
  item: MoneyWaitingItem;
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}) {
  return (
    <Box className={pick(classes, className)}>
      <Stack gap={0} miw={0}>
        <Text size={size} kind="strong">
          {item.payee}
        </Text>
        <Text size={size} tone="quiet">
          {reasonWords(item)}
        </Text>
      </Stack>
      {item.amountCents === undefined ? null : (
        <Text size={size} kind="strong" data-amount>
          <Cents cents={item.amountCents} />
        </Text>
      )}
    </Box>
  );
}

/**
What waits for a parent in the budget app: transactions to approve and ones with no category, and the way into the app.
*/
export function WaitingTile({ size }: { size?: TileSize }) {
  const review = useReview();
  const [isByAmount, setByAmount] = useState(false);
  const hasAmounts = review.data?.items?.some((item) => item.amountCents !== undefined) === true;
  const isSortable = hasAmounts && (review.data?.items?.length ?? 0) > 1 && size !== '1x1';
  return (
    <WidgetTile
      label="Waiting for a parent"
      owner="family"
      isLight
      query={review}
      {...(isSortable
        ? {
            actions: [
              {
                label: isByAmount ? 'Sort by date' : 'Sort by amount',
                onRun: () => {
                  setByAmount((was) => !was);
                },
              },
            ],
          }
        : {})}
    >
      {(data) => {
        // An absent count is not yours to see, never zero.
        if (data.unapproved === undefined || data.uncategorized === undefined) {
          return <MoreForParentsLine isMore={data.isMoreForParents} form="tile" />;
        }
        const waiting = data.unapproved + data.uncategorized;
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
        const items = data.items;
        if (size !== '1x1' && items !== undefined && items.length > 0) {
          const ordered = isByAmount
            ? items.toSorted((a, b) => (b.amountCents ?? 0) - (a.amountCents ?? 0))
            : items;
          // More wait than the server listed: "+N more" counts them with the rows left out.
          const left = Math.max(0, waiting - items.length);
          return (
            <Stack gap="xs" flex={1} mih={0}>
              <FitList
                label="Waiting for a parent"
                noun="waiting"
                items={ordered}
                keyOf={(item) => item.id}
                isTight
                isSpread
                unlisted={left}
              >
                {(item) => <WaitingRow item={item} />}
              </FitList>
              {data.link === undefined || data.link === '' ? null : (
                <TextLink href={data.link} target="_blank" rel="noreferrer" size="sm">
                  {data.linkLabel}
                </TextLink>
              )}
              {more}
            </Stack>
          );
        }
        if (waiting === 0) {
          return (
            <Stack gap="xs" flex={1}>
              <Notice
                kind="empty"
                title="Nothing waiting"
                {...(size === '1x1'
                  ? {}
                  : { detail: 'Nothing to approve and nothing without a category.' })}
              />
              {more}
            </Stack>
          );
        }
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber layout="beside" big={String(waiting)} small="waiting" />
            <Stack gap="xs">
              <Text size="sm">
                <Figure value={String(data.unapproved)} /> to approve
              </Text>
              <Text size="sm">
                <Figure value={String(data.uncategorized)} /> with no category
              </Text>
              {data.link === undefined || data.link === '' ? null : (
                <TextLink href={data.link} target="_blank" rel="noreferrer" size="sm">
                  {data.linkLabel}
                </TextLink>
              )}
              {more}
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

function ComingRow({ item, hasAmounts }: { item: MoneyComingItem; hasAmounts: boolean }) {
  return (
    <Box className={pick(classes, 'coming')} mod={{ 'no-amount': !hasAmounts }}>
      <Group gap="xs" wrap="nowrap" miw={0}>
        <Text size="sm" kind="strong">
          {item.payee}
        </Text>
        {item.isIncome ? (
          <Text size="sm" tone="quiet">
            Money in
          </Text>
        ) : null}
      </Group>
      <Text size="sm" tone="quiet" data-amount>
        {weekdayShortDay(item.on)}
      </Text>
      {hasAmounts ? (
        <Text size="sm" kind="strong" data-amount>
          {item.amountCents === undefined ? null : <Cents cents={item.amountCents} />}
        </Text>
      ) : null}
    </Box>
  );
}

/**
The scheduled transactions of the next two weeks, soonest first, money coming in marked.
*/
export function ComingTile() {
  const coming = useComing();
  return (
    <WidgetTile label="Coming up" owner="family" isLight query={coming}>
      {(data: MoneyComing) => {
        // An absent list is not yours to see, never empty.
        if (data.items === undefined) {
          return <MoreForParentsLine isMore={data.isMoreForParents} form="tile" />;
        }
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
        const hasAmounts = data.items.some((item) => item.amountCents !== undefined);
        if (data.items.length === 0) {
          return (
            <Stack gap="xs" flex={1}>
              <Notice
                kind="empty"
                title="Nothing coming"
                detail="Nothing is scheduled in the next two weeks."
              />
              {more}
            </Stack>
          );
        }
        return (
          <Stack gap="xs" flex={1} mih={0}>
            <FitList
              label="Coming up"
              noun="scheduled"
              items={data.items}
              keyOf={(item) => `${item.id}-${item.on}`}
              isTight
              isSpread
            >
              {(item) => <ComingRow item={item} hasAmounts={hasAmounts} />}
            </FitList>
            {more}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
The sheet a parent's notice opens.
*/
export const WAITING_SHEET = 'money.waiting';

/**
Every transaction that waits for a parent, in the order the server sent them, and the way into the budget app.
*/
export function WaitingSheet({ subject, onClose }: SheetProperties) {
  const review = useReview();
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Waiting for a parent">
      <QueryState query={review} errorTitle="Could not load what waits">
        {(data) => {
          if (data.unapproved === undefined || data.uncategorized === undefined) {
            return <Notice kind="not-shown" title="Only parents see what waits" />;
          }
          const items = data.items ?? [];
          if (items.length === 0) {
            return <Notice kind="empty" title="Nothing waiting" />;
          }
          return (
            <Stack gap="sm" className={pick(classes, 'waitingSheet')}>
              <Panel kind="outlined" p={0}>
                <Stack gap={0} role="list" aria-label="Waiting for a parent">
                  {items.map((item) => (
                    <Box key={item.id} role="listitem" className={pick(classes, 'waitingItem')}>
                      <WaitingRow item={item} size="lg" className="waitingBig" />
                    </Box>
                  ))}
                </Stack>
              </Panel>
              {data.link === undefined || data.link === '' ? null : (
                <TextLink href={data.link} target="_blank" rel="noreferrer" size="sm">
                  {data.linkLabel}
                </TextLink>
              )}
            </Stack>
          );
        }}
      </QueryState>
    </Sheet>
  );
}
