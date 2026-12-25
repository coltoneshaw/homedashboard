import { Box } from '@mantine/core';
import type { CSSProperties } from 'react';
import { flowColour, pick, Text } from '@/shared/ds';
import type { MoneyFlowMonth } from '@/lib/wire';
import { formatCents } from './amounts';
import { monthShort } from './budgetWords';
import classes from './Money.module.css';

/**
Whether nothing came in that month: a parent's own amount says so; for anyone
else it is the cap the server gives money out with nothing in.
*/
function hasNothingIn(month: MoneyFlowMonth): boolean {
  return month.inCents === undefined
    ? month.inOutPercent >= 999
    : month.inCents === 0 && (month.outCents ?? 0) > 0;
}

/**
What a month drew: money in and money out in cents for a parent. A reader the
server gave no amounts sees every month with the same money in and the share
as money out.
*/
function amounts(month: MoneyFlowMonth) {
  if (month.inCents === undefined || month.outCents === undefined) {
    // The cap of a month with nothing in is no amount: nothing is drawn for it.
    return hasNothingIn(month)
      ? { into: 0, out: 0, isMoney: false }
      : { into: 100, out: month.inOutPercent, isMoney: false };
  }
  return { into: month.inCents, out: month.outCents, isMoney: true };
}

function saidOf(month: MoneyFlowMonth): string {
  const name = monthShort(month.month);
  if (hasNothingIn(month)) return `${name}: nothing came in`;
  const { into, out, isMoney } = amounts(month);
  return isMoney
    ? `${name}: ${formatCents(out)} out of ${formatCents(into)} in`
    : `${name}: ${month.inOutPercent} percent of what came in went out`;
}

/**
The months kept, each as money in and money out side by side, touching, with the
months apart and what was left over under each one, for a parent. Both boxes
are as tall as their money, on one scale.
*/
export function FlowMonths({ months }: { months: readonly MoneyFlowMonth[] }) {
  const room = Math.max(
    ...months.map((month) => {
      const { into, out } = amounts(month);
      return Math.max(into, out);
    }),
    1,
  );
  const last = months.length - 1;
  type Style = CSSProperties & Record<`--${string}`, string>;
  const height = (money: number): Style => ({
    '--box-height': `${Math.max((money / room) * 100, 2)}%`,
  });
  return (
    <Box className={pick(classes, 'flowFrame')}>
      <Box
        className={pick(classes, 'flowMonths')}
        role="img"
        aria-label={`Money out against money in, by month. ${months.map((month) => saidOf(month)).join('. ')}.`}
      >
        {months.map((month, index) => {
          const { into, out, isMoney } = amounts(month);
          const isNothing = hasNothingIn(month);
          const left = into - out;
          return (
            <Box key={month.month} className={pick(classes, 'flowMonth')} aria-hidden>
              <Box className={pick(classes, 'flowPair')}>
                <Box
                  className={pick(classes, 'flowBox')}
                  style={{ ...height(into), '--fill': flowColour.in }}
                />
                <Box
                  className={pick(classes, 'flowBox')}
                  style={{ ...height(out), '--fill': flowColour.out }}
                />
              </Box>
              <Text
                size="sm"
                tone="quiet"
                {...(index === last ? { kind: 'strong' as const } : {})}
                className={pick(classes, 'flowWord')}
              >
                {monthShort(month.month)}
              </Text>
              {isMoney || isNothing ? (
                <Text size="xs" tone="quiet" className={pick(classes, 'flowWord')}>
                  {isNothing ? 'None in' : `${left >= 0 ? '+' : '-'}${formatCents(Math.abs(left))}`}
                </Text>
              ) : null}
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
