import { AreaChart, DonutChart } from '@mantine/charts';
import { Box, Group, Stack } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { MoneyAmounts } from '@/lib/wire';
import {
  Badge,
  BigNumber,
  CategoryBars,
  Figure,
  MarkRow,
  Notice,
  PaceBar,
  SpendCalendar,
  Text,
  tileSpan,
  Title,
} from '@/shared/ds';
import { byAttention, isOverLimit } from './budgetWords';
import { useBudget } from './useBudget';

const dollars = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  maximumFractionDigits: 0,
});

/**
Whole cents as dollars: 124600 is "$1,246".
*/
function formatCents(cents: number): string {
  return dollars.format(Math.round(cents / 100));
}

/**
"$1,246 of $1,600" for what a limit spent, or what a pot holds against its
target. Undefined when the reader was sent no amounts: the tile then keeps to
shares.
*/
function amountWords(amounts: MoneyAmounts | undefined): string | undefined {
  if (amounts === undefined) return undefined;
  if (amounts.spentCents !== undefined && amounts.limitCents !== undefined) {
    return `${formatCents(amounts.spentCents)} of ${formatCents(amounts.limitCents)}`;
  }
  if (amounts.savedCents !== undefined) {
    return amounts.targetCents === undefined
      ? formatCents(amounts.savedCents)
      : `${formatCents(amounts.savedCents)} of ${formatCents(amounts.targetCents)}`;
  }
  return undefined;
}

/**
`amountWords` as a tile draws them: through `Figure`, so the eye at the top
of the wall hides them with the screen's other numbers. Nothing when the
reader was sent no amounts.
*/
function AmountWords({ amounts }: { amounts: MoneyAmounts | undefined }) {
  const words = amountWords(amounts);
  return words === undefined ? null : <Figure value={words} />;
}

/**
How many categories a tile has room to list, by how many cells tall it is.
*/
const ROWS_SHOWN = [3, 7, 11] as const;

/**
The month's budget as bars against how much of the month has gone: the
categories the server sends whoever is at this screen, the fullest first.
Percentages, bars and words; a parent's answer also carries amounts, shown
under each bar.
*/
export function BudgetTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const room = ROWS_SHOWN[tileSpan(size).rows - 1] ?? ROWS_SHOWN[0];
  return (
    <WidgetTile
      label="This month's budget"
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
            <Text
              size="sm"
              tone="quiet"
            >{`Day ${data.day} of ${data.days} · the line is today`}</Text>
            <Text tone={over > 0 ? 'attention' : 'quiet'} kind="strong">
              {over > 0
                ? `${over} of ${categories.length} at their limit`
                : 'Every category has room left'}
            </Text>
            <CategoryBars
              label="Budget by category"
              categories={shown.map((category) => ({
                id: category.id,
                name: category.name,
                percent: category.percent,
                ...(amountWords(category.amounts) !== undefined && {
                  amount: amountWords(category.amounts) ?? '',
                }),
              }))}
            />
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
  return (
    <WidgetTile
      label="How the year is going"
      {...(followed.state === 'ready' && { hint: followed.metric.name })}
      followed={followed}
      ifUnlinked={
        <Notice
          kind="empty"
          title="No category picked"
          detail="While arranging, set this tile to one of the budget's limits."
        />
      }
      goneTitle="That category has gone"
      goneDetail="While arranging, pick another of the budget's limits."
    >
      {(metric) => <YearMarks name={metric.name} months={metric.reading.history ?? []} />}
    </WidgetTile>
  );
}

export function YearMarks({
  name,
  months,
}: {
  name: string;
  months: readonly { label: string; value: number }[];
}) {
  if (months.length === 0) {
    return (
      <Notice kind="empty" title="No months yet" detail="The year fills in as months finish." />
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
    <Group gap="lg" justify="space-between" align="center">
      <Stack gap={0}>
        <Title order={3}>{`${monthsUnder} of ${past} months under`}</Title>
        <Text tone="quiet">Coral is a month that went over.</Text>
      </Stack>
      <Box flex={1} miw="60%">
        <MarkRow marks={marks} label={`Months under the limit, ${name}`} />
      </Box>
    </Group>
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
percentage, and a bar with a mark where today is. A parent also sees what
was spent of the limit.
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
            <Stack gap={0}>
              <BigNumber big={`${used}%`} small="used" />
              {amountWords(data.total?.amounts) === undefined ? null : (
                <Text size="sm">
                  <AmountWords amounts={data.total?.amounts} />
                </Text>
              )}
            </Stack>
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
                : `${over} ${over === 1 ? 'category' : 'categories'} at ${over === 1 ? 'its' : 'their'} limit`}
            </Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
Spending day by day: the month as a calendar where a darker square is a
bigger spending day. Shades are shares of the busiest day; a parent also sees the month's total.
*/
export function SpendCalendarTile() {
  const budget = useBudget();
  return (
    <WidgetTile
      label="Spending day by day"
      owner="family"
      query={budget}
      isEmpty={(data) => data.spending.length === 0}
      emptyTitle="No spending to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const hasAmounts =
          data.spending.length > 0 && data.spending.every((day) => day.spentCents !== undefined);
        let spent = 0;
        for (const day of data.spending) spent += day.spentCents ?? 0;
        return (
          <Stack gap="xs" flex={1}>
            {hasAmounts ? (
              <Text size="sm" kind="strong">
                <Figure value={formatCents(spent)} /> spent this month
              </Text>
            ) : null}
            <SpendCalendar
              month={data.month}
              passedDays={data.day}
              today={data.day}
              levels={Array.from(
                { length: data.days },
                (_, index) => data.spending.find((entry) => entry.day === index + 1)?.level ?? 0,
              )}
              label={`Spending on each of the first ${data.day} days of the month`}
            />
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

const SLICE_COLORS = ['blue.6', 'orange.5', 'teal.6', 'grape.5', 'yellow.5', 'gray.5'] as const;

/**
The size before the box has been measured, and where nothing measures (tests).
*/
const UNMEASURED = 96;

/**
The donut fills the square its box gives it, as the shared ring does.
*/
function WentDonut({ data }: { data: { name: string; value: number; color: string }[] }) {
  const { ref, width, height } = useElementSize();
  const across = Math.floor(Math.min(width, height)) || UNMEASURED;
  return (
    <Box ref={ref} flex="0 0 40%" h="100%" mih={0}>
      <DonutChart
        size={across}
        style={{ width: across, height: across, minWidth: across, minHeight: across }}
        thickness={Math.max(6, Math.round(across * 0.16))}
        strokeWidth={0}
        withTooltip={false}
        chartLabel="Spent"
        data={data}
      />
    </Box>
  );
}

/**
Where the money went: each category's share of the month's spending as a
donut, the biggest four named beside it. Shares only, never an amount.
*/
export function WentTile() {
  const budget = useBudget();
  return (
    <WidgetTile
      label="Where the money went"
      owner="family"
      query={budget}
      isEmpty={(data) => data.went.length === 0}
      emptyTitle="No spending to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const slices = data.went.map((share, index) => ({
          name: share.name,
          value: share.percent,
          color: SLICE_COLORS[index % SLICE_COLORS.length] ?? 'gray.5',
        }));
        return (
          <Group gap="lg" wrap="nowrap" align="center" flex={1}>
            <WentDonut data={slices} />
            <Stack gap="xs" flex={1} miw={0}>
              {slices.slice(0, 4).map((slice) => (
                <Group key={slice.name} gap="xs" wrap="nowrap">
                  <Box
                    w="var(--mantine-spacing-xs)"
                    h="var(--mantine-spacing-xs)"
                    style={{
                      borderRadius: '50%',
                      background: `var(--mantine-color-${slice.color.replace('.', '-')})`,
                    }}
                  />
                  <Text size="sm" kind="strong" flex={1}>
                    {slice.name}
                  </Text>
                  <Text size="sm">{`${slice.value}%`}</Text>
                </Group>
              ))}
            </Stack>
          </Group>
        );
      }}
    </WidgetTile>
  );
}

/**
All savings, month by month, as a line: each month's savings as a share of
the best month. A parent also sees what the pots hold.
*/
export function SavingsTile() {
  const budget = useBudget();
  return (
    <WidgetTile
      label="All savings"
      owner="family"
      query={budget}
      isEmpty={(data) => data.savings.length === 0}
      emptyTitle="No savings to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const last = data.savings.at(-1);
        return (
          <Stack gap="xs" flex={1} mih={0}>
            {last?.savedCents === undefined ? null : (
              <Text size="sm" kind="strong">
                <AmountWords
                  amounts={{
                    savedCents: last.savedCents,
                    ...(last.targetCents !== undefined && { targetCents: last.targetCents }),
                  }}
                />
              </Text>
            )}
            {last?.ofTarget === undefined ? null : (
              <Text size="sm" kind="strong">{`${last.ofTarget}% of the way to every goal`}</Text>
            )}
            <AreaChart
              h="100%"
              mih="9em"
              data={data.savings}
              dataKey="month"
              series={[{ name: 'ofHighest', label: 'Saved', color: 'teal.6' }]}
              curveType="natural"
              unit="%"
              withDots={false}
              withTooltip={false}
              withYAxis={false}
              gridAxis="none"
              tickLine="none"
            />
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
