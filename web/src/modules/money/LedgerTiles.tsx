import { Group, Stack } from '@mantine/core';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, Notice, Text, TextLink } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import type { MoneyComing, MoneyComingItem } from '@/lib/wire';
import { Big } from './parts';
import { useComing, useReview } from './useLedger';

/**
What waits for a parent in the budget app: transactions to approve and ones with no category, and the way into the app.
*/
export function WaitingTile() {
  const review = useReview();
  return (
    <WidgetTile label="Waiting for a parent" owner="family" query={review}>
      {(data) => {
        const waiting = data.unapproved + data.uncategorized;
        if (waiting === 0) {
          return (
            <Notice
              kind="empty"
              title="Nothing waiting"
              detail="Every transaction is approved and in a category."
            />
          );
        }
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <Big value={String(waiting)} small="waiting" />
            <Stack gap="xs">
              <Text size="sm">{`${data.unapproved} to approve`}</Text>
              <Text size="sm">{`${data.uncategorized} with no category`}</Text>
              {data.link === '' ? null : (
                <TextLink href={data.link} target="_blank" rel="noreferrer" size="sm">
                  {data.linkLabel}
                </TextLink>
              )}
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

const ROWS: Partial<Record<TileSize, number>> = { '2x2': 7, '2x1': 3, '1x1': 2 };

function rowsFor(size: TileSize): number {
  return ROWS[size] ?? 3;
}

function ComingRow({ item }: { item: MoneyComingItem }) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm">
      <Text size="sm" kind="strong">
        {item.payee}
      </Text>
      <Group gap="xs" wrap="nowrap">
        {item.isIncome ? <Badge>In</Badge> : null}
        <Text size="sm" tone="quiet" style={{ whiteSpace: 'nowrap' }}>
          {weekdayShortDay(item.on)}
        </Text>
      </Group>
    </Group>
  );
}

/**
The scheduled transactions of the next two weeks, soonest first, money coming in marked.
*/
export function ComingTile({ size }: WidgetProperties<unknown>) {
  const coming = useComing();
  return (
    <WidgetTile label="Coming up" owner="family" query={coming}>
      {(data: MoneyComing) => {
        if (data.items.length === 0) {
          return (
            <Notice
              kind="empty"
              title="Nothing coming"
              detail="Nothing is scheduled in the next two weeks."
            />
          );
        }
        const room = rowsFor(size);
        const shown = data.items.slice(0, room);
        const hidden = data.items.length - shown.length;
        return (
          <Stack gap="xs" flex={1}>
            {shown.map((item) => (
              <ComingRow key={`${item.id}-${item.on}`} item={item} />
            ))}
            {hidden > 0 ? <Text size="sm" tone="quiet">{`+${hidden} more`}</Text> : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
