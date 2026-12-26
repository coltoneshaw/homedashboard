import { Box, Flex, Group, Stack } from '@mantine/core';
import { weekdayOf } from '@/lib/dates';
import type { MoneyBudget } from '@/lib/wire';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, heatColour, pick, Text, tileSpan, BigNumber, PaceBar } from '@/shared/ds';
import { Cents } from './amounts';
import {
  againstLastWeek,
  bigDayCount,
  biggestDay,
  dearestWeekday,
  wentSentence,
} from './budgetFacts';
import classes from './Money.module.css';
import { FAINT } from './colors';
import { useBudget } from './useBudget';

/*
The active color for every ranked bar: the length says the share.
*/
const RANKED = 'var(--wall-active, var(--mantine-primary-color-filled))';

const LETTERS = ['M', 'T', 'W', 'T', 'F', 'S', 'S'];

function shade(isReal: boolean, isPast: boolean, level: number): string {
  if (isPast) return heatColour(level);
  return isReal ? FAINT : 'transparent';
}

function Square({ data, day }: { data: MoneyBudget; day: number }) {
  const isReal = day >= 1 && day <= data.days;
  const isPast = isReal && day <= data.day;
  const level = data.spending.find((each) => each.day === day)?.level ?? 0;
  return (
    <Box
      className={pick(classes, 'square')}
      mod={{ later: isReal && !isPast, after: day > data.days || day < 1, today: day === data.day }}
      style={{ background: shade(isReal, isPast, level) }}
    />
  );
}

function Letters() {
  return (
    <Box className={pick(classes, 'week')}>
      {LETTERS.map((letter, index) => (
        <Text key={index} size="sm" tone="quiet" ta="center">
          {letter}
        </Text>
      ))}
    </Box>
  );
}

function Month({ data }: { data: MoneyBudget }) {
  const offset = weekdayOf(data.month) - 1;
  const cells = Array.from(
    { length: Math.ceil((offset + data.days) / 7) * 7 },
    (_, index) => index - offset + 1,
  );
  return (
    <Stack gap="xs" flex={1} miw={0} mih={0}>
      <Letters />
      <Box
        className={pick(classes, 'week')}
        mod={{ wide: true }}
        style={{ '--weeks': String(cells.length / 7) }}
        role="img"
        aria-label={`Spending on each day of ${data.month.slice(0, 7)}`}
      >
        {cells.map((day, index) => (
          <Square key={index} data={data} day={day} />
        ))}
      </Box>
    </Stack>
  );
}

/**
Spending day by day. The smallest size is this week as seven squares; the
wide one the whole month beside the big days, the dearest weekday, how it
compares with last week and the biggest day; the big one the month across
the full width. A darker square is a bigger day, days to come are thin marks.
*/
export function SpendCalendarTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols, rows } = tileSpan(size);
  return (
    <WidgetTile
      label="Spending day by day"
      owner="family"
      isLight
      query={budget}
      isEmpty={(data) => data.spending.length === 0}
      emptyTitle="No spending to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
      info="A darker square is a bigger day, shaded against the busiest day of the month. A ringed square is today; a thin mark is a day still to come."
    >
      {(data) => {
        const bigDays = bigDayCount(data, 1);
        const biggest = biggestDay(data);
        const week = againstLastWeek(data);
        const weekday = dearestWeekday(data);
        if (cols === 1) {
          const weekStart = data.day - 6;
          const bigThisWeek = bigDayCount(data, weekStart);
          return (
            <Stack flex={1} gap="xs" justify="space-between" mih={0}>
              <BigNumber
                layout="beside"
                isAmount={false}
                big={String(bigThisWeek)}
                small={bigThisWeek === 1 ? 'big day this week' : 'big days this week'}
              />
              <Stack gap="xs">
                <Letters />
                <Box
                  className={pick(classes, 'week')}
                  role="img"
                  aria-label="Spending each day this week"
                >
                  {Array.from({ length: 7 }, (_, index) => (
                    <Square key={index} data={data} day={weekStart + index} />
                  ))}
                </Box>
              </Stack>
            </Stack>
          );
        }
        const facts = [
          ...(weekday ? [`${weekday} cost the most`] : []),
          ...(week ? [week] : []),
          ...(biggest ? [`Biggest: ${biggest}`] : []),
        ];
        const bigDaysWords = `big ${bigDays === 1 ? 'day' : 'days'}`;
        if (rows === 1) {
          return (
            <Flex flex={1} gap="xl" mih={0} align="stretch">
              <Box style={{ flex: '0 0 43%', minWidth: 0 }}>
                <Month data={data} />
              </Box>
              <Stack gap="xs" justify="space-between" flex={1} miw={0}>
                <BigNumber
                  layout="beside"
                  isAmount={false}
                  big={String(bigDays)}
                  small={bigDaysWords}
                />
                <FitList
                  label="About the month"
                  items={facts}
                  keyOf={(fact) => fact}
                  noun="facts"
                  signature={facts.join('|')}
                >
                  {(fact) => (
                    <Text size="sm" truncate="end">
                      {fact}
                    </Text>
                  )}
                </FitList>
              </Stack>
            </Flex>
          );
        }
        return (
          <Stack flex={1} gap="lg" mih={0} justify="space-between">
            <Month data={data} />
            <Group justify="space-between" wrap="nowrap" align="flex-end">
              <BigNumber
                layout="beside"
                isAmount={false}
                big={String(bigDays)}
                small={bigDaysWords}
              />
              <Stack gap={0} align="flex-end">
                {facts.slice(0, 2).map((fact) => (
                  <Text key={fact} size="md">
                    {fact}
                  </Text>
                ))}
              </Stack>
            </Group>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
One ranked row of Where the money went: the name, the share as a bar in one
quiet colour, then the share and the amount in the columns every row shares.
A reader sent no amounts has the share alone.
*/
function RankedRow({
  share,
  cents,
}: {
  share: MoneyBudget['went'][number];
  cents: number | undefined;
}) {
  return (
    <Box className={pick(classes, 'ranked')} mod={{ 'no-amount': cents === undefined }}>
      <Text size="md" kind="strong">
        {share.name}
      </Text>
      <PaceBar
        weight="band"
        track="active"
        value={share.percent}
        color={RANKED}
        label={`${share.name}: ${share.percent} percent of what was spent`}
      />
      <Text size="md" tone="quiet" className={pick(classes, 'percent')}>{`${share.percent}%`}</Text>
      {cents === undefined ? null : (
        <Text size="md" kind="strong" className={pick(classes, 'amount')}>
          <Cents cents={cents} />
        </Text>
      )}
    </Box>
  );
}

/**
Where the money went, ranked: the biggest share said in a sentence, then each
category as a bar with its share and amount in columns. The smallest size names
the biggest share; the wide one is the ranked rows that fit; the big one adds
the sentence. A parent is sent amounts beside the shares.
*/
export function WentTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols, rows } = tileSpan(size);
  return (
    <WidgetTile
      label="Where the money went"
      owner="family"
      isLight
      query={budget}
      isEmpty={(data) => data.went.length === 0}
      emptyTitle="No spending to show"
      emptyDetail="A parent says who sees each part of the budget under Visibility."
    >
      {(data) => {
        const spentOf = (id: string) =>
          data.categories.find((category) => category.id === id)?.amounts?.spentCents;
        const biggest = data.went[0];
        if (cols === 1 && biggest) {
          const spent = spentOf(biggest.id);
          return (
            <Stack flex={1} gap="xs" justify="space-between" mih={0}>
              <Text size="md" kind="strong" truncate="end">
                {biggest.name}
              </Text>
              <BigNumber
                layout="beside"
                isAmount={false}
                big={`${biggest.percent}%`}
                small="of what was spent"
              />
              <Text size="sm" tone="quiet">
                {spent === undefined ? 'The biggest share' : <Cents cents={spent} />}
              </Text>
            </Stack>
          );
        }
        const list = (
          <FitList
            label="Where the money went"
            items={data.went}
            keyOf={(share) => share.id}
            noun="categories"
            isSpread
            signature={String(rows)}
          >
            {(share) => <RankedRow share={share} cents={spentOf(share.id)} />}
          </FitList>
        );
        if (rows === 1) return list;
        return (
          <Stack flex={1} gap="xs" mih={0}>
            <Text size="md" kind="strong">
              {wentSentence(data.went)}
            </Text>
            {list}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
