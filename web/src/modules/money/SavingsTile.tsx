import { AreaChart } from '@mantine/charts';
import { Box, Flex, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import type { WidgetProperties } from '@/shared/board';
import { WidgetTile } from '@/shared/board';
import { Badge, Figure, Text, tileSpan } from '@/shared/ds';
import type { MoneySavings } from '@/lib/wire';
import { formatCents } from './amounts';
import { monthShort } from './budgetWords';
import { TICK } from './colors';
import { Big } from './parts';
import { useBudget } from './useBudget';

const FLOW_GREEN = 'var(--mantine-color-teal-6)';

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
        <Figure value={formatCents(step)} /> this month
      </>
    ) : (
      <>
        <Figure value={formatCents(-step)} /> less this month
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
            {step === undefined ? null : (
              <Box>
                <Badge size="md" tone="good">
                  {step}
                </Badge>
              </Box>
            )}
          </Stack>
        );
        if (cols === 1) return <Stack flex={1}>{summary}</Stack>;
        const months = data.savings.slice(-6).map((month) => ({
          label: monthShort(month.month),
          value: share(month),
        }));
        return (
          <Flex flex={1} gap="lg" align="stretch" mih={0}>
            <Box w="38%">{summary}</Box>
            <Box flex={1} mih={0}>
              <AreaChart
                h="100%"
                data={months}
                dataKey="label"
                series={[{ name: 'value', label: 'Saved', color: FLOW_GREEN }]}
                curveType="natural"
                unit="%"
                strokeWidth={3}
                fillOpacity={0.45}
                withGradient
                withDots={false}
                withTooltip={false}
                gridAxis="none"
                tickLine="none"
                textColor="currentColor"
                xAxisProps={{ tick: TICK, tickMargin: 6 }}
                withYAxis={false}
              />
            </Box>
          </Flex>
        );
      }}
    </WidgetTile>
  );
}
