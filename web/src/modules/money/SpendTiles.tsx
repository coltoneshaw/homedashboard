import { DonutChart } from '@mantine/charts';
import { Box, Flex, Group, Stack } from '@mantine/core';
import { useElementSize } from '@mantine/hooks';
import { weekdayOf } from '@/lib/dates';
import type { MoneyBudget } from '@/lib/wire';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  heatColour,
  ListRow,
  pick,
  RowList,
  sliceColour,
  rowsForSize,
  Text,
  tileSpan,
} from '@/shared/ds';
import { Cents } from './amounts';
import { againstLastWeek, bigDayCount, biggestDay, dearestWeekday } from './budgetFacts';
import classes from './Money.module.css';
import { FAINT } from './colors';
import { Big, Dot } from './parts';
import { useBudget } from './useBudget';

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
              <Big
                value={String(bigThisWeek)}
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
                <Big value={String(bigDays)} small={bigDaysWords} />
                <Stack gap={0}>
                  {facts.map((fact) => (
                    <Text key={fact} size="sm">
                      {fact}
                    </Text>
                  ))}
                </Stack>
              </Stack>
            </Flex>
          );
        }
        return (
          <Stack flex={1} gap="lg" mih={0} justify="space-between">
            <Month data={data} />
            <Group justify="space-between" wrap="nowrap" align="flex-end">
              <Big value={String(bigDays)} small={bigDaysWords} />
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
The size before the box has been measured, and where nothing measures (tests).
*/
const UNMEASURED = 96;
const DONUT_2X2 = 150;

/**
Where the money went: each category's share of the month's spending as a
donut. The smallest size names the biggest share; the wide one every share
with its percent and amount; the big one every share as a row. A parent sees
amounts in place of shares.
*/
export function WentTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols, rows } = tileSpan(size);
  const { ref, width, height } = useElementSize();
  const measured =
    Math.floor(Math.min(width * (cols === 1 ? 1 : 0.48), height * 0.82)) || UNMEASURED;
  const across = rows === 2 ? DONUT_2X2 : measured;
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
        const spentOf = (id: string) =>
          data.categories.find((category) => category.id === id)?.amounts?.spentCents;
        const words = (share: (typeof data.went)[number]) => {
          const spent = spentOf(share.id);
          return spent === undefined ? `${share.percent}%` : <Cents cents={spent} />;
        };
        const biggest = data.went[0];
        const donut = (
          <DonutChart
            size={across}
            style={{ width: across, height: across, minHeight: across }}
            thickness={Math.round(across * 0.17)}
            strokeWidth={0}
            paddingAngle={3}
            withTooltip={false}
            pieProps={{ isAnimationActive: false }}
            chartLabel="Spent"
            data={data.went.map((share, index) => ({
              name: share.name,
              value: share.percent,
              color: sliceColour(index),
            }))}
          />
        );
        if (cols === 1) {
          return (
            <Stack flex={1} gap="xs" mih={0}>
              <Box ref={ref} flex={1} mih={0} pos="relative">
                <Box pos="absolute" inset={0} style={{ display: 'grid', placeItems: 'center' }}>
                  {donut}
                </Box>
              </Box>
              {biggest ? (
                <Group gap="xs" wrap="nowrap">
                  <Dot color={sliceColour(0)} />
                  <Text size="sm" kind="strong" truncate="end">
                    {biggest.name} {words(biggest)}
                  </Text>
                </Group>
              ) : null}
            </Stack>
          );
        }
        if (rows === 1) {
          // The ring leaves the names at least half the row, so a narrow tile keeps them whole.
          const wide = Math.floor(Math.min(height * 0.8, width * 0.36)) || 190;
          const all = (
            <DonutChart
              size={wide}
              style={{ width: wide, height: wide, minHeight: wide }}
              thickness={Math.round(wide * 0.17)}
              strokeWidth={0}
              paddingAngle={3}
              withTooltip={false}
              pieProps={{ isAnimationActive: false }}
              chartLabel="Spent"
              data={data.went.map((share, index) => ({
                name: share.name,
                value: share.percent,
                color: sliceColour(index),
              }))}
            />
          );
          return (
            <Flex ref={ref} flex={1} gap="xl" align="center" mih={0}>
              <Box style={{ flexShrink: 0, lineHeight: 0 }}>{all}</Box>
              <Stack gap={0} flex={1} miw={0}>
                {data.went.slice(0, 6).map((share, index) => (
                  <Group key={share.id} gap="sm" wrap="nowrap">
                    <Dot color={sliceColour(index)} />
                    <Text size="sm" kind="strong" flex={1} truncate="end">
                      {share.name}
                    </Text>
                    {spentOf(share.id) === undefined || width < 560 ? null : (
                      <Text
                        size="sm"
                        tone="quiet"
                        className={pick(classes, 'percent')}
                      >{`${share.percent}%`}</Text>
                    )}
                    <Text size="sm" className={pick(classes, 'amount')}>
                      {words(share)}
                    </Text>
                  </Group>
                ))}
              </Stack>
            </Flex>
          );
        }
        const shown = data.went.slice(0, rowsForSize(size, [4, 8]));
        return (
          <Stack flex={1} gap="sm" mih={0}>
            <Flex gap="xl" align="center">
              <Box style={{ flexShrink: 0, lineHeight: 0 }}>{donut}</Box>
              {biggest ? (
                <Stack gap={0} miw={0}>
                  <Text size="md">Biggest share</Text>
                  <Text kind="strong" size="lg" truncate="end">
                    {biggest.name} {words(biggest)}
                  </Text>
                </Stack>
              ) : null}
            </Flex>
            <RowList label="Where the money went" total={data.went.length} isSpread>
              {shown.map((share, index) => (
                <ListRow
                  key={share.id}
                  name={share.name}
                  value={
                    <Group gap="sm" wrap="nowrap">
                      <Text size="md" kind="strong">
                        {words(share)}
                      </Text>
                      <Dot color={sliceColour(index)} />
                    </Group>
                  }
                />
              ))}
            </RowList>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
