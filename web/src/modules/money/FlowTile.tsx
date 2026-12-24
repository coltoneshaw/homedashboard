import { Stack } from '@mantine/core';
import { WidgetTile } from '@/shared/board';
import { Figure, limitFill, MarkRow, Text } from '@/shared/ds';
import type { MoneyFlow } from '@/lib/wire';
import { formatCents } from './amounts';
import { monthShort } from './budgetWords';
import { Big, ThinBar } from './parts';
import { useBudget } from './useBudget';

/**
Each month kept as a mark: under what came in, or over it. This month is
still going.
*/
function monthMarks(flow: MoneyFlow) {
  const stateOf = (percent: number, index: number) => {
    if (index === flow.months.length - 1) return 'now' as const;
    return percent > 100 ? ('missed' as const) : ('done' as const);
  };
  return flow.months.map((month, index) => ({
    label: monthShort(month.month).slice(0, 1),
    state: stateOf(month.inOutPercent, index),
  }));
}

/**
This month's money out against its money in, as the server worked it out:
a share, the months kept, and for a parent the amounts. A reader the server
sent no flow draws nothing here, not even an empty box.
*/
export function FlowTile() {
  const budget = useBudget();
  return (
    <WidgetTile label="Money in and out" owner="family" query={budget}>
      {(data) => {
        const flow = data.flow;
        if (flow?.inOutPercent === undefined) return null;
        const percent = flow.inOutPercent;
        const { inCents, outCents } = flow;
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <Big
              value={`${percent}%`}
              small={percent > 100 ? 'out against 100 in' : 'of what came in went out'}
            />
            <Stack gap="xs">
              {inCents === undefined || outCents === undefined ? null : (
                <Text size="sm">
                  <Figure value={`${formatCents(outCents)} out of ${formatCents(inCents)} in`} />
                </Text>
              )}
              <ThinBar
                value={percent}
                color={limitFill(percent)}
                label={`${percent} percent of the money in has gone out`}
              />
              {flow.months.length > 1 ? (
                <MarkRow marks={monthMarks(flow)} label="Months that spent less than came in" />
              ) : null}
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
