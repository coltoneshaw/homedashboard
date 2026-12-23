import { AreaChart } from '@mantine/charts';
import { Box, Flex, Group, SimpleGrid, Stack } from '@mantine/core';
import { IconArrowLeft } from '@tabler/icons-react';
import { useSearchParams } from 'react-router';
import {
  Badge,
  BigNumber,
  Button,
  Dialog,
  Icon,
  PageBar,
  PinPad,
  Ring,
  samplePeople,
  Text,
  Tile,
  TileGrid,
  WallScreen,
} from '@/shared/ds';
import { mockupNav } from './mockupNav';
import { daysLeft, familyGoals, kidsMoney, monthGone, weekDays } from './kidsMoneySample';
import type { KidMoney } from './kidsMoneySample';

const family = samplePeople.map((person) => ({
  id: person.id,
  name: person.name,
  color: person.color,
  left: person.left,
}));

/**
Bar and today-mark sizes in pixels: a bar is six, its mark twelve by two.
*/
const BAR = 6;
const MARK = 12;
const MARK_WIDTH = 2;

const INK = 'var(--mantine-color-text)';
const FAINT = 'color-mix(in srgb, var(--mantine-color-text) 12%, transparent)';
const tick = { fontSize: 'var(--mantine-font-size-sm)', fill: 'currentColor' };

/**
A bar no taller than six pixels (standing rule 2), with an optional today mark
no taller than twelve.
*/
function ThinBar({
  value,
  today,
  label,
  color = INK,
}: {
  value: number;
  today?: number;
  label: string;
  color?: string;
}) {
  return (
    <Box pos="relative" h={MARK} role="img" aria-label={label}>
      <Box
        pos="absolute"
        left={0}
        right={0}
        top={3}
        h={BAR}
        style={{ background: FAINT, borderRadius: 3, overflow: 'hidden' }}
      >
        <Box
          h="100%"
          style={{
            width: `${Math.min(value, 100)}%`,
            background: color,
            borderRadius: 3,
          }}
        />
      </Box>
      {today === undefined ? null : (
        <Box
          pos="absolute"
          top={0}
          h={MARK}
          w={MARK_WIDTH}
          style={{ left: `${today}%`, background: INK, borderRadius: 1 }}
        />
      )}
    </Box>
  );
}

function GoalTile({ money, color }: { money: KidMoney; color: string | undefined }) {
  const { goal } = money;
  const isBehind = goal.percent < goal.pace;
  return (
    <Tile
      label={goal.name}
      size="2x2"
      {...(color ? { color } : { tone: 'plain' as const })}
      isRaised
    >
      <Stack gap="sm" flex={1} justify="space-between" mih={0}>
        <Box flex={1} mih={{ base: 180, sm: 0 }} style={{ display: 'grid', placeItems: 'center' }}>
          <Box
            h="100%"
            style={{
              aspectRatio: '1',
              maxWidth: '100%',
              ['--drawing-height' as string]: '100%',
            }}
          >
            <Ring value={goal.percent} label={goal.name} />
          </Box>
        </Box>
        <Group justify="space-between" wrap="nowrap" gap="sm">
          <Badge size="md" tone={isBehind ? 'attention' : 'good'}>
            {goal.words}
          </Badge>
          <Text size="md" kind="strong">{`Done around ${goal.doneBy}`}</Text>
        </Group>
      </Stack>
    </Tile>
  );
}

function SpendingTile({ money }: { money: KidMoney }) {
  const used = 100 - money.spending.left;
  const isLow = money.spending.left < 20;
  return (
    <Tile label="My spending money" size="2x1">
      <Stack gap="xs" flex={1} justify="space-between">
        <Group justify="space-between" align="center" wrap="nowrap">
          <BigNumber big={`${money.spending.left}%`} small="left this month" />
          <Badge size="md" tone={isLow ? 'attention' : 'plain'}>
            {money.spending.words}
          </Badge>
        </Group>
        <Text size="md">{`You have used ${used}%, and ${monthGone}% of the month has gone.`}</Text>
        <Stack gap="xs">
          <ThinBar
            value={used}
            today={monthGone}
            label={`${used} percent of spending money used, ${monthGone} percent of the month gone`}
          />
          <Group justify="space-between">
            <Text size="sm" tone="quiet">
              Used
            </Text>
            <Text size="sm" tone="quiet">
              Today
            </Text>
          </Group>
        </Stack>
      </Stack>
    </Tile>
  );
}

function StreakTile({ money, color }: { money: KidMoney; color: string | undefined }) {
  const { goal } = money;
  return (
    <Tile label="Saving streak" size="1x1">
      <Stack gap="sm" flex={1} justify="space-between">
        <BigNumber
          big={String(goal.streak)}
          small={goal.streak === 1 ? 'month in a row' : 'months in a row'}
        />
        <Marks
          marks={goal.lastSix}
          label="The last six months, added or not"
          {...(color ? { color } : {})}
        />
        <Text size="sm">
          {goal.lastSix.at(-1) === true
            ? `Added each of the last ${goal.streak} months`
            : `Add some this month to make it ${goal.streak + 1}`}
        </Text>
      </Stack>
    </Tile>
  );
}

function ClimbTile({
  money,
  color = 'var(--mantine-color-teal-6)',
}: {
  money: KidMoney;
  color: string | undefined;
}) {
  return (
    <Tile label={`${money.goal.name}, month by month`} size="2x1">
      <Box flex={1} mih={{ base: 160, sm: 0 }}>
        <AreaChart
          h="100%"
          data={[...money.goal.climb]}
          dataKey="label"
          series={[{ name: 'value', label: 'How far', color: color }]}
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
          yAxisProps={{ domain: [0, 100] }}
        />
      </Box>
    </Tile>
  );
}

function KeptTile({ money, color = FAINT }: { money: KidMoney; color: string | undefined }) {
  return (
    <Tile label="Spending money left over" size="2x1">
      <Flex flex={1} gap="sm" align="flex-end" mih={{ base: 140, sm: 0 }}>
        {money.spending.keptByMonth.map((month) => (
          <Stack key={month.label} flex={1} gap="xs" align="center" h="100%" justify="flex-end">
            <Text size="sm" kind="strong">{`${month.value}%`}</Text>
            <Box
              w="100%"
              style={{
                height: `${Math.max(month.value, 2) * 1.6}%`,
                background: color,
                borderTop: `var(--wall-border-width) solid ${INK}`,
                borderRadius: 'var(--mantine-radius-sm) var(--mantine-radius-sm) 0 0',
              }}
            />
            <Text size="sm" tone="quiet">
              {month.label}
            </Text>
          </Stack>
        ))}
      </Flex>
    </Tile>
  );
}

/**
Marks in a row, filled or not, like the streak's: the days left in the
month, or the days of this week with a buy.
*/
function Marks({
  marks,
  label,
  color = INK,
}: {
  marks: readonly boolean[];
  label: string;
  color?: string;
}) {
  return (
    <Group gap="xs" wrap="nowrap" role="img" aria-label={label}>
      {marks.map((isOn, index) => (
        <Box
          key={index}
          flex={1}
          h={MARK}
          style={{
            borderRadius: 6,
            background: isOn ? color : 'transparent',
            border: `var(--wall-border-width) solid ${isOn ? INK : FAINT}`,
          }}
        />
      ))}
    </Group>
  );
}

function DaysLeftTile({ color }: { color: string | undefined }) {
  const marks = Array.from({ length: 11 }, (_, index) => index < daysLeft);
  return (
    <Tile label="Days left" size="1x1">
      <Stack gap="sm" flex={1} justify="space-between">
        <BigNumber big={String(daysLeft)} small="to go" />
        <Marks
          marks={marks}
          label={`${daysLeft} days left this month`}
          {...(color ? { color } : {})}
        />
        <Text size="md">Spending money starts again on January 1</Text>
      </Stack>
    </Tile>
  );
}

function BuysTile({ money, color }: { money: KidMoney; color: string | undefined }) {
  const days = money.spending.buysByDay;
  return (
    <Tile label="Buys this week" size="1x1">
      <Stack gap="sm" flex={1} justify="space-between">
        <BigNumber big={String(money.spending.buysThisWeek)} small="so far" />
        <Stack gap="xs">
          <Marks
            marks={days.map((count) => count > 0)}
            label="Days this week with a buy"
            {...(color ? { color } : {})}
          />
          <Group gap="xs" wrap="nowrap">
            {weekDays.map((day, index) => (
              <Text key={index} size="sm" tone="quiet" flex={1} ta="center">
                {day}
              </Text>
            ))}
          </Group>
        </Stack>
        <Text size="md">From your spending money</Text>
      </Stack>
    </Tile>
  );
}

/**
How much of their spending money a day keeps it lasting to the end of the
month: a share, never an amount.
*/
function LastTile({ money }: { money: KidMoney }) {
  const perDay = Math.max(1, Math.floor(money.spending.left / daysLeft));
  return (
    <Tile label="Make it last" size="1x1">
      <Stack gap="sm" flex={1} justify="space-between">
        <BigNumber big={`${perDay}%`} small="a day" />
        <Text size="md">{`Use about ${perDay}% of your spending money each day and it lasts to January 1`}</Text>
      </Stack>
    </Tile>
  );
}

function FamilyGoalsTile() {
  return (
    <Tile label="Our family goals" size="4x1" tone="sun">
      <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="xl" flex={1}>
        {familyGoals.map((goal) => (
          <Stack key={goal.id} gap="sm" miw={0} justify="space-between">
            <Text size="md" kind="strong" truncate>
              {goal.name}
            </Text>
            <BigNumber big={`${goal.percent}%`} small="of the way" />
            <ThinBar value={goal.percent} label={`${goal.name}: ${goal.percent} percent`} />
            <Text size="md">{goal.words}</Text>
          </Stack>
        ))}
      </SimpleGrid>
    </Tile>
  );
}

/**
The drawing of the PIN ask does nothing when used: it is a picture only.
*/
function stayOpen() {
  return undefined;
}

/**
Draft of what a kid sees on the Money screen, for approval. Their own saving
goal and spending money, and the family's goals, in percentages, bars and
words; never an amount, never a sibling's, never the family budget. Sample
data only. `?kid=4` draws it for the other kid; `?pin=1` draws the kid's
own PIN ask that comes first on the wall, with nothing of their money behind it.
*/
export function KidsMoneyMockup() {
  const [query] = useSearchParams();
  const kidId = Number(query.get('kid') ?? '3');
  const money = kidsMoney.find((entry) => entry.kidId === kidId) ?? kidsMoney[0];
  const kid = samplePeople.find((person) => person.id === money?.kidId);
  if (!money || !kid) return null;
  const isAsking = query.get('pin') === '1';
  return (
    <WallScreen
      active="/money"
      nav={mockupNav}
      people={family}
      faces={{
        href: (id) => `/design/mockups/money-kids?kid=${id}`,
        label: (name) => `${name}'s money`,
        activeId: kid.id,
      }}
      header={
        <PageBar
          title={`${kid.name}'s money`}
          actions={
            <Button kind="quiet" leftSection={<Icon of={IconArrowLeft} />}>
              Back to everyone
            </Button>
          }
        />
      }
    >
      {isAsking ? (
        <Dialog opened onClose={stayOpen} title={`${kid.name}'s PIN`} centered size="lg">
          <Stack gap="lg" align="center">
            <Text kind="strong">{`${kid.name}, tap your PIN to open your money`}</Text>
            <PinPad onComplete={stayOpen} />
          </Stack>
        </Dialog>
      ) : (
        <TileGrid columns={{ base: 1, sm: 6 }} squares={{ across: 6, down: 3 }}>
          <GoalTile money={money} color={kid.color} />
          <SpendingTile money={money} />
          <StreakTile money={money} color={kid.color} />
          <DaysLeftTile color={kid.color} />
          <ClimbTile money={money} color={kid.color} />
          <KeptTile money={money} color={kid.color} />
          <FamilyGoalsTile />
          <BuysTile money={money} color={kid.color} />
          <LastTile money={money} />
        </TileGrid>
      )}
    </WallScreen>
  );
}
