import { Box } from '@mantine/core';
import { useElementSize, useMergedRef } from '@mantine/hooks';
import { useLayoutEffect, useRef } from 'react';
import type { CSSProperties } from 'react';
import { Figure, flowColour, pick, Text } from '@/shared/ds';
import type { MoneyFlowMonth } from '@/lib/wire';
import { formatCents, formatCentsShort } from './amounts';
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

/**
The least room two neighbors' amounts keep between them, in pixels.
*/
const MIN_GAP = 4;

function leftOver(left: number, format: (cents: number) => string): string {
  return `${left >= 0 ? '+' : '-'}${format(Math.abs(left))}`;
}

/**
What was left over as a sign and an amount, in full and (when it is shorter) as a short figure a
narrow row can switch to.
*/
function LeftOver({ left }: { left: number }) {
  const full = leftOver(left, formatCents);
  const brief = leftOver(left, formatCentsShort);
  return brief === full ? (
    <Figure value={full} />
  ) : (
    <>
      <span data-full>
        <Figure value={full} />
      </span>
      <span data-brief>
        <Figure value={brief} />
      </span>
    </>
  );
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
  const { ref: sizeReference, width } = useElementSize<HTMLDivElement>();
  const frame = useRef<HTMLDivElement>(null);
  // The amounts are tried in full first and set short (data-short) when two
  // neighbors would touch, before the browser paints, so nothing flickers.
  useLayoutEffect(() => {
    const node = frame.current;
    if (!node) return;
    delete node.dataset['short'];
    const rects = [...node.querySelectorAll('[data-leftover]')].map((each) =>
      each.getBoundingClientRect(),
    );
    const isTouching = rects.some((rect, at) => {
      const next = rects[at + 1];
      return next !== undefined && rect.right + MIN_GAP > next.left;
    });
    if (isTouching) node.dataset['short'] = '';
  }, [width, months]);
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
    <Box ref={useMergedRef(sizeReference, frame)} className={pick(classes, 'flowFrame')}>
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
                <Text size="xs" tone="quiet" className={pick(classes, 'flowWord')} data-leftover>
                  {isNothing ? 'None in' : <LeftOver left={left} />}
                </Text>
              ) : null}
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
