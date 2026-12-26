import { Box, Stack } from '@mantine/core';
import { useElementSize, useMergedRef } from '@mantine/hooks';
import { useLayoutEffect, useRef } from 'react';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Figure, limitFill, MarkRow, pick, Text, tileSpan, BigNumber, PaceBar } from '@/shared/ds';
import type { MoneyFlow } from '@/lib/wire';
import { formatCents } from './amounts';
import { monthShort } from './budgetWords';
import { isNothingIn } from './budgetFacts';
import classes from './Money.module.css';
import { FlowMonths } from './FlowMonths';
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
export function FlowTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols } = tileSpan(size);
  const { ref: sizeReference, height, width } = useElementSize<HTMLDivElement>();
  const box = useRef<HTMLDivElement>(null);
  const reference = useMergedRef(sizeReference, box);
  // The months are tried in the flow first and taken out of it (display none)
  // when they do not fit, before the browser paints, so a tile never has
  // content past its box and nothing flickers.
  const months = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const node = box.current;
    const marks = months.current;
    if (!node || !marks) return;
    marks.style.display = '';
    if (node.scrollHeight > node.clientHeight + 1) marks.style.display = 'none';
  }, [height, width, budget.data]);
  return (
    <WidgetTile label="Money in and out" owner="family" isLight query={budget}>
      {(data) => {
        const flow = data.flow;
        if (flow?.inOutPercent === undefined) return null;
        const percent = flow.inOutPercent;
        const { inCents, outCents } = flow;
        if (isNothingIn(flow)) {
          return (
            <Stack gap="xs" flex={1}>
              <Text size="md" kind="strong">
                Nothing in yet this month.
              </Text>
              {outCents === undefined ? null : (
                <Text size="sm">
                  <Figure value={`${formatCents(outCents)} out so far`} />
                </Text>
              )}
            </Stack>
          );
        }
        if (cols > 1) {
          const kept = flow.months.slice(-6);
          return (
            <Stack ref={reference} gap="sm" flex={1} mih={0}>
              <BigNumber
                layout="beside"
                isAmount={false}
                big={`${percent}%`}
                small={percent > 100 ? 'out against 100 in' : 'of what came in went out'}
              />
              {inCents === undefined || outCents === undefined ? null : (
                <Text size="sm">
                  <Figure value={`${formatCents(outCents)} out of ${formatCents(inCents)} in`} />
                </Text>
              )}
              <Box ref={months} className={pick(classes, 'flowHold')}>
                <FlowMonths months={kept} />
              </Box>
            </Stack>
          );
        }
        return (
          <Stack ref={reference} gap="sm" flex={1} mih={0} justify="space-between">
            <BigNumber
              layout="beside"
              isAmount={false}
              big={`${percent}%`}
              small={percent > 100 ? 'out against 100 in' : 'of what came in went out'}
            />
            <Stack gap="xs">
              {inCents === undefined || outCents === undefined ? null : (
                <Text size="sm">
                  <Figure value={`${formatCents(outCents)} out of ${formatCents(inCents)} in`} />
                </Text>
              )}
              <PaceBar
                weight="band"
                value={percent}
                color={limitFill(percent)}
                label={`${percent} percent of the money in has gone out`}
              />
              {flow.months.length > 1 ? (
                <Box ref={months}>
                  <MarkRow marks={monthMarks(flow)} label="Months that spent less than came in" />
                </Box>
              ) : null}
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
