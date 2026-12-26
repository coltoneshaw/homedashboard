import { AreaChart } from '@mantine/charts';
import { Box, Flex, Stack } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import type { CSSProperties, ReactNode } from 'react';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  Badge,
  Figure,
  limitFill,
  pick,
  seriesColour,
  Text,
  tileSpan,
  Title,
  useFitting,
  useIsNumbersHidden,
} from '@/shared/ds';
import { addDays, monthDay } from '@/lib/dates';
import type { MoneyBudget } from '@/lib/wire';
import { Cents, formatCents } from './amounts';
import { climb, daysToGo, projectedPercent, totalCents } from './budgetFacts';
import { axisWords, isOverLimit } from './budgetWords';
import classes from './Money.module.css';
import { TICK } from './colors';
import { Big, ThinBar } from './parts';
import { useBudget } from './useBudget';

/**
How the whole budget is going against the month, in words.
*/
function totalWords(used: number, gone: number): string {
  if (used >= 100) return 'Nothing left this month';
  return used > gone ? 'Spending fast' : 'Spending slowly';
}

function Headline({ data, isBadged = true }: { data: MoneyBudget; isBadged?: boolean }) {
  const used = data.total?.percent ?? 0;
  const money = totalCents(data);
  const isAhead = used > data.gone;
  // A short tile draws the number smaller, then drops the rest whole, the word first.
  const { ref, shown, level } = useFitting<HTMLDivElement>(
    2,
    `${String(used)} ${String(data.gone)} ${String(isBadged)}`,
    false,
  );
  const parts = [
    <Big key="big" value={`${used}%`} small="used" isCompact={level > 0} />,
    <Stack key="bar" gap="xs">
      <Flex justify="space-between" wrap="wrap" columnGap="sm">
        <Text size="sm" style={{ whiteSpace: 'nowrap' }}>
          {money ? (
            <Figure value={`${formatCents(money.spent)} of ${formatCents(money.limit)}`} />
          ) : (
            'Today'
          )}
        </Text>
        {money ? <Text size="sm">Today</Text> : null}
      </Flex>
      <ThinBar
        value={used}
        color={limitFill(used)}
        marks={[{ at: data.gone, color: 'currentColor' }]}
        label={`Budget ${used} percent used, ${data.gone} percent of the month gone`}
      />
    </Stack>,
    ...(isBadged
      ? [
          <Box key="badge">
            <Badge size="md" tone={isAhead ? 'attention' : 'plain'}>
              {totalWords(used, data.gone)}
            </Badge>
          </Box>,
        ]
      : []),
  ];
  return (
    <Stack
      ref={ref}
      gap={level > 0 ? 'xs' : 'sm'}
      justify="space-between"
      h="100%"
      mih={0}
      style={{ overflow: 'hidden' }}
    >
      {parts.slice(0, shown ?? parts.length)}
    </Stack>
  );
}

/**
The word on how the month is going, for the end of the label row when the
tile has no room for it below.
*/
function MonthBadge({ data }: { data: MoneyBudget }) {
  const used = data.total?.percent ?? 0;
  return (
    <Badge size="md" tone={used > data.gone ? 'attention' : 'plain'}>
      {totalWords(used, data.gone)}
    </Badge>
  );
}

function remaining(data: MoneyBudget) {
  const used = data.total?.percent ?? 0;
  const left = Math.max(0, 100 - used);
  const toGo = daysToGo(data);
  const money = totalCents(data);
  const leftCents = money ? Math.max(0, money.limit - money.spent) : 0;
  const perDayShare = `${Math.round((left / toGo) * 10) / 10}%`;
  const perDayAmount = money ? <Cents cents={leftCents / toGo} /> : perDayShare;
  const perDay = toGo === 0 ? undefined : perDayAmount;
  return (
    <Stack gap="md" justify="space-around" flex={1}>
      <Stack gap={0}>
        <Title order={3}>{money ? <Cents cents={leftCents} /> : `${left}%`}</Title>
        <Text size="md">{`left for ${toGo} ${toGo === 1 ? 'day' : 'days'}`}</Text>
      </Stack>
      {perDay === undefined ? null : (
        <Stack gap={0}>
          <Title order={3}>{perDay}</Title>
          <Text size="md">a day keeps to the budget</Text>
        </Stack>
      )}
    </Stack>
  );
}

/**
The month so far against an even pace. The y axis is the budget: 0, half and
all of it, in dollars for a parent and in shares otherwise. Light lines across
carry the eye from the axis to the line.
*/
function MonthLine({ data, isCompact = false }: { data: MoneyBudget; isCompact?: boolean }) {
  const isHidden = useIsNumbersHidden();
  const points = climb(data);
  if (points.length === 0) return null;
  const top = Math.max(100, ...points.map((point) => point.spent));
  const money = totalCents(data);
  return (
    <Box flex={1} mih={0}>
      <AreaChart
        h="100%"
        data={points}
        dataKey="day"
        series={[
          { name: 'spent', label: 'Spent', color: seriesColour.spent },
          { name: 'pace', label: 'Even pace', color: seriesColour.pace },
        ]}
        curveType="monotone"
        strokeWidth={3}
        fillOpacity={0.35}
        withDots={false}
        withTooltip={false}
        withYAxis
        gridAxis="x"
        tickLine="none"
        textColor="currentColor"
        xAxisProps={{ tick: TICK, ticks: [1, 10, 20], tickMargin: 6 }}
        yAxisProps={{
          domain: [0, top],
          ticks: [0, 50, 100],
          tick: TICK,
          width: money ? (isCompact ? 56 : 64) : 44,
          tickMargin: 6,
          tickFormatter: (percent: number) => axisWords(percent, money?.limit, isHidden),
        }}
      />
    </Box>
  );
}

/**
One number with its words under it: "$330 left for 11 days".
*/
function Stat({
  value,
  words,
  size = 'md',
}: {
  value: ReactNode;
  words: string;
  size?: 'sm' | 'md';
}) {
  return (
    <Stack gap={0} flex={1} miw={0}>
      <Title order={3}>{value}</Title>
      <Text size={size}>{words}</Text>
    </Stack>
  );
}

function stats(data: MoneyBudget, size: 'sm' | 'md' = 'md', direction: 'row' | 'column' = 'row') {
  const used = data.total?.percent ?? 0;
  const left = Math.max(0, 100 - used);
  const toGo = daysToGo(data);
  const money = totalCents(data);
  const leftCents = money ? Math.max(0, money.limit - money.spent) : 0;
  const perDay = money ? (
    <Cents cents={leftCents / toGo} />
  ) : (
    `${Math.round((left / toGo) * 10) / 10}%`
  );
  return (
    <Flex gap={direction === 'column' ? 'sm' : 'lg'} align="flex-start" direction={direction}>
      <Stat
        value={money ? <Cents cents={leftCents} /> : `${left}%`}
        words={`left for ${toGo} ${toGo === 1 ? 'day' : 'days'}`}
        size={size}
      />
      {toGo === 0 ? null : <Stat value={perDay} words="a day keeps to the budget" size={size} />}
    </Flex>
  );
}

/**
The width of a 2x1 body, in pixels, under which the title has no room for the month's word beside it.
*/
const NARROW = 340;

/**
How much of the month's spending money is used: a big
percentage, and a thin bar with a mark where today is. A bigger tile adds
what is left and a day's share of it, and the month as a line against an
even pace with where it ends at this rate. A parent sees amounts in place of
shares.
*/
export function BudgetUsedTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols, rows } = tileSpan(size);
  const { ref, width } = useElementSize();
  // Too narrow for the title and the word beside it: the word goes under the bar.
  const isNarrow = width > 0 && width < NARROW;
  return (
    <WidgetTile
      label="Budget used"
      owner="family"
      query={budget}
      isEmpty={(data) => data.total === undefined}
      {...(!isNarrow && rows === 1 && cols > 1 && budget.data
        ? { status: <MonthBadge data={budget.data} /> }
        : {})}
      emptyTitle="No budget to show"
      {...(cols === 1 && rows === 1
        ? {}
        : { emptyDetail: 'A parent says who sees each part of the budget under Visibility.' })}
      info="The dark mark on the bar is today. The line is the month so far; the faint line is an even pace."
    >
      {(data) => {
        if (cols === 1) return <Headline data={data} />;
        const projected = projectedPercent(data.total?.percent ?? 0, data.gone);
        const money = totalCents(data);
        if (rows === 1) {
          return (
            <Box ref={ref} className={pick(classes, 'usedWide')}>
              <Box className={pick(classes, 'usedCols')}>
                <Box miw={0}>{<Headline data={data} isBadged={isNarrow} />}</Box>
                <Box miw={0}>{stats(data, 'sm', 'column')}</Box>
                <Box className={pick(classes, 'usedChart')}>
                  <MonthLine data={data} isCompact />
                </Box>
              </Box>
            </Box>
          );
        }
        return (
          <Stack flex={1} gap="lg" mih={0}>
            <Flex gap="xl" align="stretch">
              <Box flex={1}>
                <Headline data={data} />
              </Box>
              <Box flex={1} style={{ display: 'flex' }}>
                {remaining(data)}
              </Box>
            </Flex>
            {rows === 1 ? null : (
              <>
                <MonthLine data={data} />
                {projected === undefined ? null : (
                  <Text size="md">
                    {'At this rate the month ends at '}
                    <Text span kind="strong" inherit>
                      {money ? (
                        <Figure value={formatCents((money.limit * projected) / 100)} />
                      ) : (
                        `${projected}%`
                      )}
                    </Text>
                  </Text>
                )}
              </>
            )}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

const ACTIVE = 'var(--wall-active, var(--mantine-primary-color-filled))';

/**
One block of the strip: a day gone is filled, today outlined, a day ahead tinted.
*/
function dayStyle(index: number, today: number): CSSProperties {
  if (index < today - 1) return { background: ACTIVE };
  if (index === today - 1)
    return { boxShadow: `inset 0 0 0 calc(var(--mantine-spacing-xs) * 0.5) ${ACTIVE}` };
  return { background: `color-mix(in srgb, ${ACTIVE} 22%, transparent)` };
}

/**
What the Days left tile draws. A short tile draws the count smaller, then
drops the sentences under the strip whole.
*/
function DaysLeft({ data, over, next }: { data: MoneyBudget; over: number; next: string }) {
  const money = totalCents(data);
  const perDay = data.perDayCents;
  const leftCents = money ? Math.max(0, money.limit - money.spent) : undefined;
  const { ref, shown, level } = useFitting<HTMLDivElement>(
    2,
    `${String(data.day)} ${String(data.days)} ${String(over)}`,
    false,
  );
  const parts = [
    <Big key="big" value={String(daysToGo(data))} small="days to go" isCompact={level > 0} />,
    <Box
      key="days"
      className={pick(classes, 'days')}
      role="img"
      aria-label={`${data.day} of ${data.days} days gone`}
      style={{ gridTemplateColumns: `repeat(${data.days}, 1fr)` }}
    >
      {Array.from({ length: data.days }, (_, index) => (
        <Box key={index} className={pick(classes, 'day')} style={dayStyle(index, data.day)} />
      ))}
    </Box>,
    <Stack key="words" gap="xs">
      {leftCents === undefined || perDay === undefined ? null : (
        <Text size="sm" kind="strong">
          <Figure value={`${formatCents(leftCents)} left, about ${formatCents(perDay)} a day`} />
        </Text>
      )}
      <Text size="sm">{`Starts again on ${next}`}</Text>
      <Text size="sm" kind="strong">
        {over === 0
          ? 'No category over its limit'
          : `${over} ${over === 1 ? 'category' : 'categories'} over ${over === 1 ? 'its' : 'their'} limit`}
      </Text>
    </Stack>,
  ];
  return (
    <Stack
      ref={ref}
      gap="sm"
      flex={1}
      mih={0}
      justify="space-between"
      style={{ overflow: 'hidden' }}
    >
      {parts.slice(0, shown ?? parts.length)}
    </Stack>
  );
}

/**
The days left in the month: the number, the month as thin marks, when it
starts again and what is already over its limit. Shows no amounts.
*/
export function DaysLeftTile() {
  const budget = useBudget();
  return (
    <WidgetTile label="Days left" owner="family" isLight query={budget}>
      {(data) => {
        const over = data.categories.filter(
          (category) => category.kind === 'limit' && isOverLimit(category),
        ).length;
        const next = monthDay(addDays(data.month, data.days));
        return <DaysLeft data={data} over={over} next={next} />;
      }}
    </WidgetTile>
  );
}
