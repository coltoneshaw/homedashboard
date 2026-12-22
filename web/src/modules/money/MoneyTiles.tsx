import { Box, Group, Stack } from '@mantine/core';
import { useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, BigNumber, MarkRow, Notice, PaceBar, Text, tileSpan, Title } from '@/shared/ds';
import { byAttention, isOverLimit, paceWords, usedWords } from './budgetWords';
import { useBudget } from './useBudget';

/**
How many categories a tile has room to list, by how many cells tall it is.
*/
const ROWS_SHOWN = [3, 7, 11] as const;

/**
The month's budget as bars against how much of the month has gone: the
categories the server sends whoever is at this screen, the fullest first.
Never an amount: percentages, bars and words only.
*/
export function BudgetTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const room = ROWS_SHOWN[tileSpan(size).rows - 1] ?? ROWS_SHOWN[0];
  return (
    <WidgetTile
      label="This month's budget"
      {...(budget.data && {
        hint: `Day ${budget.data.day} of ${budget.data.days} · the line is today`,
      })}
      query={budget}
      isEmpty={(data) => byAttention(data.categories).length === 0}
      emptyTitle="No budget to show"
      emptyDetail="A parent connects the budget in Admin, and says who sees each part of it under Visibility."
    >
      {(data) => {
        const categories = byAttention(data.categories);
        const over = categories.filter((category) => isOverLimit(category)).length;
        const shown = categories.slice(0, room);
        return (
          <>
            <Text tone={over > 0 ? 'attention' : 'quiet'} kind="strong">
              {over > 0
                ? `${over} of ${categories.length} at their limit`
                : 'Every category has room left'}
            </Text>
            <Stack
              gap="xs"
              flex={1}
              justify="space-between"
              role="list"
              aria-label="Budget by category"
            >
              {shown.map((category) => (
                <Box key={category.id} role="listitem">
                  <Group justify="space-between" wrap="nowrap" gap="sm">
                    <Text kind="strong">{category.name}</Text>
                    <Group gap="sm" wrap="nowrap">
                      <Text size="sm" tone="quiet" visibleFrom="xs">
                        {paceWords(category, data.gone)}
                      </Text>
                      <Badge tone={isOverLimit(category) ? 'attention' : 'plain'}>
                        {usedWords(category)}
                      </Badge>
                    </Group>
                  </Group>
                  <PaceBar
                    value={Math.min(category.percent, 100)}
                    pace={data.gone}
                    label={`${category.name}, ${usedWords(category)}`}
                    size="lg"
                    {...(isOverLimit(category) ? { color: 'coral' } : {})}
                  />
                </Box>
              ))}
            </Stack>
            {categories.length > shown.length ? (
              <Text size="sm" tone="quiet">
                {`And ${categories.length - shown.length} more with more room`}
              </Text>
            ) : null}
          </>
        );
      }}
    </WidgetTile>
  );
}

/**
Which budget category the year is shown for.
*/
export interface YearSettings {
  /**
  The id of the category it follows, or '' until a parent picks one.
  */
  follow: string;
}

/**
How the year is going on one limit, a mark per month: under it, or over.
*/
export function YearSoFarTile({ settings }: WidgetProperties<YearSettings>) {
  const followed = useFollowed(settings.follow);
  const months = followed?.history ?? [];
  if (!followed || months.length === 0) {
    return (
      <WidgetTile label="How the year is going">
        <Notice
          kind="empty"
          title="No category picked"
          detail="While arranging, set this tile to one of the budget's limits."
        />
      </WidgetTile>
    );
  }
  const stateOf = (value: number, index: number) => {
    if (index === months.length - 1) return 'now' as const;
    return value >= 100 ? ('missed' as const) : ('done' as const);
  };
  const marks = months.map((month, index) => ({
    label: month.label.slice(0, 1),
    state: stateOf(month.value, index),
  }));
  const past = marks.length - 1;
  const monthsUnder = marks.filter((mark) => mark.state === 'done').length;
  return (
    <WidgetTile label="How the year is going" hint={followed.name}>
      <Group gap="lg" justify="space-between" align="center">
        <Stack gap={0}>
          <Title order={3}>{`${monthsUnder} of ${past} months under`}</Title>
          <Text tone="quiet">Coral is a month that went over.</Text>
        </Stack>
        <Box flex={1} miw="60%">
          <MarkRow marks={marks} label={`Months under the limit, ${followed.name}`} />
        </Box>
      </Group>
    </WidgetTile>
  );
}

/**
How the whole budget is going against the month, in words.
*/
function totalWords(used: number, gone: number): string {
  if (used >= 100) return 'Nothing left this month';
  return used > gone ? 'Ahead of the month' : 'Behind the month';
}

/**
How much of the month's spending money is used, on a dark tile: a big
percentage, and a bar with a mark where today is. Never an amount.
*/
export function BudgetUsedTile() {
  const budget = useBudget();
  return (
    <WidgetTile
      label="Budget used"
      emphasis="lead"
      query={budget}
      isEmpty={(data) => data.total === undefined}
      emptyTitle="No budget to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const used = data.total?.percent ?? 0;
        const isOver = used > data.gone;
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber big={`${used}%`} small="used" />
            <Stack gap="xs">
              <Box pos="relative" h="var(--mantine-spacing-lg)">
                <Text
                  size="sm"
                  style={{
                    position: 'absolute',
                    left: `${data.gone}%`,
                    transform: 'translateX(-50%)',
                  }}
                >
                  Today
                </Text>
              </Box>
              <PaceBar
                value={Math.min(used, 100)}
                pace={data.gone}
                label={`Budget ${used} percent used`}
                size="sm"
                {...(isOver ? { color: 'orange' } : {})}
              />
              <Badge size="md" tone={isOver ? 'attention' : 'plain'}>
                {totalWords(used, data.gone)}
              </Badge>
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
The days left in the month, a bar for each day, and how many limits are reached.
*/
export function DaysLeftTile() {
  const budget = useBudget();
  return (
    <WidgetTile label="Days left" owner="family" query={budget}>
      {(data) => {
        const left = data.days - data.day;
        const over = data.categories.filter(
          (category) => category.kind === 'limit' && isOverLimit(category),
        ).length;
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber big={String(left)} small="to go" />
            <Box
              flex={1}
              mih="var(--mantine-spacing-xl)"
              role="img"
              aria-label={`${data.day} of ${data.days} days gone`}
              style={{
                display: 'grid',
                gridTemplateColumns: `repeat(${data.days}, 1fr)`,
                gap: 3,
                alignItems: 'end',
              }}
            >
              {Array.from({ length: data.days }, (_, index) => (
                <Box
                  key={index}
                  h={index < data.day ? '100%' : '45%'}
                  style={{
                    borderRadius: 3,
                    background:
                      index < data.day
                        ? 'var(--mantine-color-text)'
                        : 'color-mix(in srgb, var(--mantine-color-text) 22%, transparent)',
                  }}
                />
              ))}
            </Box>
            <Text size="sm">
              {over === 0
                ? 'No category at its limit'
                : `${over} ${over === 1 ? 'category' : 'categories'} at its limit`}
            </Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
