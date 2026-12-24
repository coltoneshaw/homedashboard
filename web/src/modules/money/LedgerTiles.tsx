import { Box, Group, Stack } from '@mantine/core';
import { MoreForParentsLine, WidgetTile } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { FitList, Notice, Text, TextLink } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import type { MoneyComing, MoneyComingItem } from '@/lib/wire';
import { Big } from './parts';
import { useComing, useReview } from './useLedger';

/**
What waits for a parent in the budget app: transactions to approve and ones with no category, and the way into the app.
*/
export function WaitingTile({ size }: { size?: TileSize }) {
  const review = useReview();
  return (
    <WidgetTile label="Waiting for a parent" owner="family" query={review}>
      {(data) => {
        // An absent count is not yours to see, never zero.
        if (data.unapproved === undefined || data.uncategorized === undefined) {
          return <MoreForParentsLine isMore={data.isMoreForParents} form="tile" />;
        }
        const waiting = data.unapproved + data.uncategorized;
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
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

function ComingRow({ item }: { item: MoneyComingItem }) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm">
      <Group gap="xs" wrap="nowrap">
        <Text size="sm" kind="strong">
          {item.payee}
        </Text>
        {item.isIncome ? (
          <Text size="sm" tone="quiet">
            Money in
          </Text>
        ) : null}
      </Group>
      <Text size="sm" tone="quiet" style={{ whiteSpace: 'nowrap' }}>
        {weekdayShortDay(item.on)}
      </Text>
    </Group>
  );
}

/**
The scheduled transactions of the next two weeks, soonest first, money coming in marked.
*/
export function ComingTile() {
  const coming = useComing();
  return (
    <WidgetTile label="Coming up" owner="family" query={coming}>
      {(data: MoneyComing) => {
        // An absent list is not yours to see, never empty.
        if (data.items === undefined) {
          return <MoreForParentsLine isMore={data.isMoreForParents} form="tile" />;
        }
        const more = <MoreForParentsLine isMore={data.isMoreForParents} />;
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
                {(item) => <ComingRow item={item} />}
              </FitList>
            </Box>
            {more}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
