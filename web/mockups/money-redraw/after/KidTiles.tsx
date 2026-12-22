import { Box, Flex, Stack } from '@mantine/core';
import { useFamily, useFrame, WidgetTile } from '@/shared/board';
import { Badge, BigNumber, Text } from '@/shared/ds';
import { monthName } from '@/modules/money/budgetWords';
import { FAINT, INK } from '@/modules/money/colors';
import { useKidMoney } from '@/modules/money/useKidMoney';

/**
The kid's two redrawn tiles, as on the approved kids' board (docs/design/kid-money):
the pace bar is a thick fill on a grey track, and the months left over are wide
bars with rounded tops.
*/

// Drawn here until the design system's bar limit (6) is raised with the redraw.
const BAR = 14;
const MARK = 24;

function useKidColor(): string | undefined {
  const personId = useFrame()?.personId;
  const { people } = useFamily();
  return people.find((person) => person.id === personId)?.color;
}

function shortMonth(month: string): string {
  return monthName(month).slice(0, 3);
}

function ThickBar({ value, today, label }: { value: number; today: number; label: string }) {
  return (
    <Box pos="relative" h={MARK} role="img" aria-label={label}>
      <Box
        pos="absolute"
        left={0}
        right={0}
        top={(MARK - BAR) / 2}
        h={BAR}
        style={{ background: FAINT, borderRadius: BAR / 2, overflow: 'hidden' }}
      >
        <Box
          h="100%"
          style={{ width: `${Math.min(value, 100)}%`, background: INK, borderRadius: BAR / 2 }}
        />
      </Box>
      <Box
        pos="absolute"
        top={0}
        h={MARK}
        w={4}
        style={{ left: `${today}%`, background: INK, borderRadius: 2, transform: 'translateX(-50%)' }}
      />
    </Box>
  );
}

export function KidSpendingTile() {
  const money = useKidMoney();
  return (
    <WidgetTile
      label="My spending money"
      query={money}
      isEmpty={(data) => data.spending === undefined}
    >
      {(data) => {
        const spending = data.spending;
        if (!spending) return null;
        const used = 100 - spending.left;
        return (
          <Stack gap="xs" flex={1} justify="space-between">
            <Flex justify="space-between" align="center" gap="sm" wrap="wrap">
              <BigNumber big={`${spending.left}%`} small="left this month" />
              <Badge size="md" tone={spending.left < 20 ? 'attention' : 'plain'}>
                {spending.words}
              </Badge>
            </Flex>
            <Text size="md">{`You have used ${used}%, and ${data.gone}% of the month has gone.`}</Text>
            <Stack gap="xs">
              <ThickBar
                value={used}
                today={data.gone}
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

export function KidKeptTile() {
  const money = useKidMoney();
  const color = useKidColor();
  return (
    <WidgetTile
      label="Spending money left over"
      query={money}
      isEmpty={(data) => (data.spending?.keptByMonth.length ?? 0) === 0}
    >
      {(data) => {
        const kept = data.spending?.keptByMonth ?? [];
        const top = Math.max(1, ...kept.map((month) => month.percent));
        return (
          <Flex flex={1} gap="md" align="flex-end" mih={0}>
            {kept.map((month) => (
              <Stack key={month.month} flex={1} gap="xs" align="center" h="100%" justify="flex-end">
                <Text size="sm" kind="strong">{`${month.percent}%`}</Text>
                <Box
                  role="img"
                  aria-label={`${shortMonth(month.month)}: ${month.percent} percent kept`}
                  w="100%"
                  style={{
                    height: `${Math.max((month.percent / top) * 66, 2)}%`,
                    background: color ?? FAINT,
                    borderTop: `var(--wall-border-width) solid ${INK}`,
                    borderRadius: 'var(--mantine-radius-sm) var(--mantine-radius-sm) 0 0',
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
