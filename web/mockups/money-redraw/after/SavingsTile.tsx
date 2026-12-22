import { AreaChart } from '@mantine/charts';
import { Box, Flex, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import type { WidgetProperties } from '@/shared/board';
import { WidgetTile } from '@/shared/board';
import { Badge, Figure, seriesColour, Text, tileSpan } from '@/shared/ds';
import type { MoneySavings } from '@/lib/wire';
import { Cents, formatCents } from '@/modules/money/amounts';
import { monthShort } from '@/modules/money/budgetWords';
import { TICK } from '@/modules/money/colors';
import { Big, ThinBar } from '@/modules/money/parts';
import { useBudget } from '@/modules/money/useBudget';

/**
How far along the savings are: of their targets when they have them, otherwise of their best month.
*/
function share(month: MoneySavings): number {
  return month.ofTarget ?? month.ofHighest;
}

function monthStep(last: MoneySavings, before: MoneySavings | undefined): ReactNode {
  if (before === undefined) return undefined;
  if (last.savedCents !== undefined && before.savedCents !== undefined) {
    const step = last.savedCents - before.savedCents;
    return step >= 0 ? (
      <>
        <Cents cents={step} /> this month
      </>
    ) : (
      <>
        <Cents cents={-step} /> less this month
      </>
    );
  }
  const points = share(last) - share(before);
  if (points === 0) return 'Level this month';
  return points > 0 ? `Up ${points} points this month` : `Down ${-points} points this month`;
}

/**
All savings, month by month: how far they are, the month's step, and the
last six months as a line at the wide size. A parent sees what the pots hold.
*/
export function SavingsTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols } = tileSpan(size);
  const latest = budget.data?.savings.at(-1);
  const stepWords = latest ? monthStep(latest, budget.data?.savings.at(-2)) : undefined;
  const status =
    stepWords === undefined ? undefined : (
      <Badge size="md" tone="good">
        {stepWords}
      </Badge>
    );
  return (
    <WidgetTile
      label="All savings"
      {...(status ? { status } : {})}
      owner="family"
      query={budget}
      isEmpty={(data) => data.savings.length === 0}
      emptyTitle="No savings to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const last = data.savings.at(-1);
        if (last === undefined) return null;
        const step = monthStep(last, data.savings.at(-2));
        const summary = (
          <Stack gap="sm" justify="space-between" h="100%">
            <Big
              value={`${share(last)}%`}
              small={last.ofTarget === undefined ? 'of best month' : 'saved'}
            />
            {last.savedCents === undefined ? null : (
              <Text size="sm" kind="strong">
                <Figure
                  value={
                    last.targetCents === undefined
                      ? formatCents(last.savedCents)
                      : `${formatCents(last.savedCents)} of ${formatCents(last.targetCents)}`
                  }
                />
              </Text>
            )}
            <ThinBar
              value={share(last)}
              color={seriesColour.saved}
              label={`Savings ${share(last)} percent of the way`}
            />
          </Stack>
        );
        if (cols === 1) return <Stack flex={1}>{summary}</Stack>;
        const months = data.savings.slice(-6).map((month) => ({
          label: monthShort(month.month),
          value: share(month),
        }));
        const values = months.map((month) => month.value);
        const low = Math.max(0, Math.min(...values) - 5);
        const high = Math.min(100, Math.max(...values) + 3);
        return (
          <Flex flex={1} gap="md" align="stretch" mih={0}>
            <Box flex="none">{summary}</Box>
            <Box flex={1} mih={0}>
              <AreaChart
                h="100%"
                data={months}
                dataKey="label"
                series={[{ name: 'value', label: 'Saved', color: seriesColour.saved }]}
                curveType="natural"
                unit="%"
                strokeWidth={3}
                fillOpacity={0.45}
                withGradient
                withDots
                dotProps={{ r: 4, strokeWidth: 0 }}
                withTooltip={false}
                gridAxis="none"
                tickLine="none"
                textColor="currentColor"
                xAxisProps={{ tick: TICK, tickMargin: 6, padding: { left: 12, right: 12 } }}
                withYAxis={false}
                yAxisProps={{ domain: [low, high] }}
              />
            </Box>
          </Flex>
        );
      }}
    </WidgetTile>
  );
}
