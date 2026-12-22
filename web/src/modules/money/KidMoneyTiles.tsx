import { AreaChart } from "@mantine/charts";
import { Box, Flex, SimpleGrid, Stack } from "@mantine/core";
import { useFamily, useFrame, useNow, WidgetTile } from "@/shared/board";
import type { WidgetProperties } from "@/shared/board";
import {
  Badge,
  barMaxPx,
  BigNumber,
  MarkRow,
  PaceBar,
  Ring,
  Segments,
  Text,
} from "@/shared/ds";
import { addDays } from "@/lib/dates";
import type {
  MoneyKid,
  MoneyKidGoal,
  MoneyKidSpending,
  MoneyMonth,
} from "@/lib/wire";
import { monthName } from "./budgetWords";
import { useKidMoney } from "./useKidMoney";

const INK = "var(--mantine-color-text)";
/**
The month a day falls in, counted from year 0: "2026-12-14" is 24323.
*/
function monthIndexOf(day: string): number {
  return Number(day.slice(0, 4)) * 12 + Number(day.slice(5, 7)) - 1;
}

/**
The first day of the month after a day's: "2027-01-01" for "2026-12-14".
*/
function nextMonthFirst(day: string): string {
  const next = monthIndexOf(day) + 1;
  const month = String((next % 12) + 1).padStart(2, "0");
  return `${String(Math.floor(next / 12))}-${month}-01`;
}

/**
How many days the month of a day has.
*/
function daysInMonth(day: string): number {
  return Number(addDays(nextMonthFirst(day), -1).slice(8, 10));
}

const tick = { fontSize: "var(--mantine-font-size-sm)", fill: "currentColor" };
const INITIALS = "JFMAMJJASOND";
const WEEK = ["M", "T", "W", "T", "F", "S", "S"] as const;

/**
The words a kid sees when a parent has not given them a goal, and when the
server could not be reached. Kept in one place so the tiles say the same thing.
*/
const NO_GOAL = {
  emptyTitle: "No saving goal yet",
  emptyDetail: "A parent can give you a goal in Admin.",
};
const NO_SPENDING = {
  emptyTitle: "No spending money yet",
  emptyDetail: "A parent can give you some in Admin.",
};

/**
The kid this board is for, by their colour; the family's own colour when it has none.
*/
function useKidColor(): string | undefined {
  const personId = useFrame()?.personId;
  const { people } = useFamily();
  return people.find((person) => person.id === personId)?.color;
}

function goalOf(data: MoneyKid): MoneyKidGoal | undefined {
  return data.goal;
}

function spendingOf(data: MoneyKid): MoneyKidSpending | undefined {
  return data.spending;
}

/**
A short month name from the first day of a month the server wrote: "Feb".
*/
function shortMonth(month: string): string {
  return monthName(month).slice(0, 3);
}

/**
The highest value in a chart, at least 1, so a chart scales to its own data
and a kid with small numbers does not get a half-empty tile.
*/
function highest(months: readonly MoneyMonth[]): number {
  return Math.max(1, ...months.map((month) => month.percent));
}

export function KidGoalTile({ size }: WidgetProperties<unknown>) {
  const money = useKidMoney();
  const color = useKidColor();
  return (
    <WidgetTile
      label={money.data?.goal?.name ?? "My saving goal"}
      {...(color ? { owner: { color } } : {})}
      query={money}
      isEmpty={(data) => goalOf(data) === undefined}
      {...NO_GOAL}
    >
      {(data) => {
        const goal = goalOf(data);
        if (!goal) return null;
        const isBehind = goal.percent < goal.pace;
        return (
          <Stack gap="sm" flex={1} justify="space-between" mih={0}>
            <Box
              flex={1}
              mih={size === "2x2" ? { base: 180, sm: 0 } : 0}
              style={{ display: "grid", placeItems: "center" }}
            >
              <Box
                h="100%"
                style={{
                  aspectRatio: "1",
                  maxWidth: "100%",
                  ["--drawing-height" as string]: "100%",
                }}
              >
                <Ring
                  value={goal.percent}
                  label={goal.name}
                  {...(color ? { color } : {})}
                />
              </Box>
            </Box>
            <Flex justify="space-between" align="center" gap="sm" wrap="wrap">
              <Badge size="md" tone={isBehind ? "attention" : "good"}>
                {goal.words}
              </Badge>
              {goal.doneBy ? (
                <Text
                  size="md"
                  kind="strong"
                >{`Done around ${shortMonth(goal.doneBy)}`}</Text>
              ) : null}
            </Flex>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

export function KidSpendingTile() {
  const money = useKidMoney();
  return (
    <WidgetTile
      label="My spending money"
      query={money}
      isEmpty={(data) => spendingOf(data) === undefined}
      {...NO_SPENDING}
    >
      {(data) => {
        const spending = spendingOf(data);
        if (!spending) return null;
        const used = 100 - spending.left;
        return (
          <Stack gap="xs" flex={1} justify="space-between">
            <Flex justify="space-between" align="center" gap="sm" wrap="wrap">
              <BigNumber big={`${spending.left}%`} small="left this month" />
              <Badge
                size="md"
                tone={spending.left < 20 ? "attention" : "plain"}
              >
                {spending.words}
              </Badge>
            </Flex>
            <Text size="md">{`You have used ${used}%, and ${data.gone}% of the month has gone.`}</Text>
            <Stack gap="xs">
              <PaceBar
                size="sm"
                value={used}
                pace={data.gone}
                label={`${used} percent of spending money used`}
              />
              <Flex justify="space-between">
                <Text size="sm" tone="quiet">
                  Used
                </Text>
                <Text size="sm" tone="quiet">
                  Today
                </Text>
              </Flex>
            </Stack>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

export function KidStreakTile() {
  const money = useKidMoney();
  const color = useKidColor();
  const { today } = useNow();
  return (
    <WidgetTile
      label="Saving streak"
      query={money}
      isEmpty={(data) => goalOf(data) === undefined}
      {...NO_GOAL}
    >
      {(data) => {
        const goal = goalOf(data);
        if (!goal) return null;
        const last = goal.lastSix.length - 1;
        const marks = goal.lastSix.map((isDone, index) => {
          const at = monthIndexOf(today) - (last - index);
          return {
            label: INITIALS.charAt(((at % 12) + 12) % 12),
            state: isDone ? ("done" as const) : ("missed" as const),
          };
        });
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber
              big={String(goal.streak)}
              small={goal.streak === 1 ? "month in a row" : "months in a row"}
            />
            <MarkRow
              marks={marks}
              label="The last six months, added or not"
              {...(color ? { color } : {})}
            />
            <Text size="sm">
              {goal.lastSix.at(-1) === true
                ? `Added each of the last ${goal.streak} months`
                : `Add some this month to make it ${goal.streak + 1}`}
            </Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

export function KidClimbTile() {
  const money = useKidMoney();
  const color = useKidColor();
  return (
    <WidgetTile
      label={
        money.data?.goal
          ? `${money.data.goal.name}, month by month`
          : "Month by month"
      }
      query={money}
      isEmpty={(data) => (goalOf(data)?.climb.length ?? 0) === 0}
      {...NO_GOAL}
    >
      {(data) => {
        const climb = goalOf(data)?.climb ?? [];
        return (
          <Box flex={1} mih={{ base: 160, sm: 0 }}>
            <AreaChart
              h="100%"
              data={climb.map((month) => ({
                label: shortMonth(month.month),
                value: month.percent,
              }))}
              dataKey="label"
              series={[
                {
                  name: "value",
                  label: "How far",
                  color: color ?? "var(--mantine-color-teal-6)",
                },
              ]}
              curveType="natural"
              unit="%"
              strokeWidth={3}
              fillOpacity={0.7}
              withDots={false}
              withTooltip={false}
              gridAxis="none"
              tickLine="none"
              textColor={INK}
              xAxisProps={{ tick, tickMargin: 8 }}
              withYAxis={false}
              // Scaled to its own highest value, not to 100.
              yAxisProps={{ domain: [0, highest(climb)] }}
            />
          </Box>
        );
      }}
    </WidgetTile>
  );
}

export function KidKeptTile() {
  const money = useKidMoney();
  const color = useKidColor();
  return (
    <WidgetTile
      label="Spending money left over"
      query={money}
      isEmpty={(data) => (spendingOf(data)?.keptByMonth.length ?? 0) === 0}
      emptyTitle="Nothing to show yet"
      emptyDetail="Once a month has finished, what you kept shows here."
    >
      {(data) => {
        const kept = spendingOf(data)?.keptByMonth ?? [];
        const top = highest(kept);
        return (
          <Flex flex={1} gap="sm" align="flex-end" mih={{ base: 140, sm: 0 }}>
            {kept.map((month) => (
              <Stack
                key={month.month}
                flex={1}
                gap="xs"
                align="center"
                h="100%"
                justify="flex-end"
              >
                <Text size="sm" kind="strong">{`${month.percent}%`}</Text>
                <Box
                  role="img"
                  aria-label={`${shortMonth(month.month)}: ${month.percent} percent kept`}
                  style={{
                    width: barMaxPx * 2,
                    maxWidth: "100%",
                    // Tall in proportion to the highest month, so small numbers still fill the tile.
                    height: `${Math.max((month.percent / top) * 70, 2)}%`,
                    background:
                      color ??
                      "color-mix(in srgb, var(--mantine-color-text) 12%, transparent)",
                    borderRadius:
                      "var(--mantine-radius-sm) var(--mantine-radius-sm) 0 0",
                  }}
                />
                <Text size="sm" tone="quiet">
                  {shortMonth(month.month)}
                </Text>
              </Stack>
            ))}
          </Flex>
        );
      }}
    </WidgetTile>
  );
}

export function KidDaysLeftTile() {
  const money = useKidMoney();
  const color = useKidColor();
  const { today } = useNow();
  return (
    <WidgetTile
      label="Days left"
      query={money}
      isEmpty={(data) => spendingOf(data) === undefined}
      {...NO_SPENDING}
    >
      {(data) => {
        const total = Math.max(data.daysLeft, daysInMonth(today));
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber big={String(data.daysLeft)} small="to go" />
            <Segments
              size="sm"
              total={total}
              filled={Math.min(data.daysLeft, total)}
              label={`${data.daysLeft} days left this month`}
              {...(color ? { color } : {})}
            />
            <Text size="md">{`Spending money starts again on 1 ${monthName(nextMonthFirst(today))}`}</Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

export function KidBuysTile() {
  const money = useKidMoney();
  const color = useKidColor();
  return (
    <WidgetTile
      label="Buys this week"
      query={money}
      isEmpty={(data) => spendingOf(data) === undefined}
      {...NO_SPENDING}
    >
      {(data) => {
        const spending = spendingOf(data);
        if (!spending) return null;
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber big={String(spending.buysThisWeek)} small="so far" />
            <MarkRow
              label="Days this week with a buy"
              marks={spending.buysByDay.map((count, index) => ({
                label: WEEK[index] ?? "",
                state: count > 0 ? ("done" as const) : ("open" as const),
              }))}
              {...(color ? { color } : {})}
            />
            <Text size="md">From your spending money</Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
How much of their spending money a day keeps it lasting to the end of the
month: a share, never an amount.
*/
export function KidLastTile() {
  const money = useKidMoney();
  return (
    <WidgetTile
      label="Make it last"
      query={money}
      isEmpty={(data) => spendingOf(data) === undefined}
      {...NO_SPENDING}
    >
      {(data) => {
        const spending = spendingOf(data);
        if (!spending) return null;
        if (spending.left <= 0) {
          return (
            <Stack gap="sm" flex={1} justify="space-between">
              <BigNumber stacked big={spending.words} small="this month" />
            </Stack>
          );
        }
        const perDay = Math.floor(spending.left / Math.max(data.daysLeft, 1));
        const isSmall = perDay < 1;
        return (
          <Stack gap="sm" flex={1} justify="space-between">
            <BigNumber
              stacked={isSmall}
              big={isSmall ? "Less than 1%" : `${perDay}%`}
              small="a day"
            />
            <Text size="md">
              {isSmall
                ? "Use less than 1% of your spending money each day and it lasts to the end of the month"
                : `Use about ${perDay}% of your spending money each day and it lasts to the end of the month`}
            </Text>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

export function KidFamilyGoalsTile() {
  const money = useKidMoney();
  return (
    <WidgetTile
      label="Our family goals"
      owner="family"
      query={money}
      isEmpty={(data) => data.family.length === 0}
      emptyTitle="No family goals yet"
      emptyDetail="A parent can share one with everyone in Admin."
    >
      {(data) => (
        <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="xl" flex={1}>
          {data.family.map((goal) => (
            <Stack key={goal.id} gap="sm" miw={0} justify="space-between">
              <Text size="md" kind="strong" truncate>
                {goal.name}
              </Text>
              <BigNumber big={`${goal.percent}%`} small="of the way" />
              <PaceBar
                size="sm"
                value={goal.percent}
                label={`${goal.name}: ${goal.percent} percent`}
              />
              <Text size="md">{goal.words}</Text>
            </Stack>
          ))}
        </SimpleGrid>
      )}
    </WidgetTile>
  );
}
