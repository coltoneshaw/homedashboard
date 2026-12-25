import { Box, Stack } from '@mantine/core';
import { useState } from 'react';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { FitList, Notice, pick, Text, TextLink } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import type { MoneyComing, MoneyComingItem, MoneyWaitingItem } from '@/lib/wire';
import { Cents, formatCents } from './amounts';
import classes from './Money.module.css';
import { Big } from './parts';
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

function WaitingRow({ item }: { item: MoneyWaitingItem }) {
  return (
    <Box className={pick(classes, 'waiting')}>
      <Stack gap={0} miw={0}>
        <Text size="sm" kind="strong" truncate="end">
          {item.payee}
        </Text>
        <Text size="sm" tone="quiet" truncate="end">
          {reasonWords(item)}
        </Text>
      </Stack>
      {item.amountCents === undefined ? null : (
        <Text size="sm" kind="strong" data-amount>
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
          const left = waiting - items.length;
          return (
            <Stack gap="xs" flex={1} mih={0}>
              <Box flex={1} mih={0}>
                <FitList
                  label="Waiting for a parent"
                  noun="waiting"
                  items={ordered}
                  keyOf={(item) => item.id}
                  isTight
                  isSpread
                >
                  {(item) => <WaitingRow item={item} />}
                </FitList>
              </Box>
              {left > 0 ? (
                <Text size="sm" tone="quiet">{`${left} more in the budget app`}</Text>
              ) : null}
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
            <Big value={String(waiting)} small="waiting" />
            <Stack gap="xs">
              <Text size="sm">{`${data.unapproved} to approve`}</Text>
              <Text size="sm">{`${data.uncategorized} with no category`}</Text>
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
      <Stack gap={0} miw={0}>
        <Text size="sm" kind="strong" truncate="end">
          {item.payee}
        </Text>
        {item.isIncome ? (
          <Text size="sm" tone="quiet">
            Money in
          </Text>
        ) : null}
      </Stack>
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
            <Box flex={1} mih={0}>
              <FitList
                label="Coming up"
                noun="scheduled"
                items={data.items}
                keyOf={(item) => `${item.id}-${item.on}`}
                isTight
              >
                {(item) => <ComingRow item={item} hasAmounts={hasAmounts} />}
              </FitList>
            </Box>
            {more}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
