import { Badge, Box, Button, Flex, Group, Stack, Text, Title } from '@mantine/core';
import { MarkRow, Notice, PaceBar, PersonAvatar, samplePeople, Tile } from '@/shared/ds';
import { byAttention, isOverLimit, paceWords, usedWords } from './budgetWords';
import { sampleCategories, sampleCheckIn, sampleEatingOutYear, sampleMonth } from './moneyFixtures';
import type { Approval } from './moneyFixtures';
import { useMoney } from './moneyStore';

const answerWords = { yes: 'Yes', 'not-now': 'Not now' } as const;

/**
Who asked for something, as a face and the words beside it.
*/
function Asked({ approval }: { approval: Approval }) {
  const asker = samplePeople.find((person) => person.id === approval.askerId);
  return (
    <Group gap="md" wrap="nowrap" flex={1} miw={0}>
      {asker ? <PersonAvatar name={asker.name} color={asker.color} /> : null}
      <Stack gap={0} miw={0}>
        <Text fw={700}>{approval.what}</Text>
        <Text size="sm" c="dimmed">
          {asker ? `${asker.name} · ${approval.detail}` : approval.detail}
        </Text>
      </Stack>
    </Group>
  );
}

/**
The month's budget as bars against how much of the month has gone. Never an
amount: percentages, bars and words only.
*/
export function BudgetTile() {
  const categories = byAttention(sampleCategories);
  const over = categories.filter((category) => isOverLimit(category)).length;
  return (
    <Tile
      label="This month's budget"
      hint={`Day ${sampleMonth.day} of ${sampleMonth.days} · the line is today`}
    >
      <Text c={over > 0 ? 'coral' : 'dimmed'} fw={700}>
        {over > 0
          ? `${over} of ${categories.length} at their limit`
          : 'Every category has room left'}
      </Text>
      <Stack gap="xs" flex={1} justify="space-between" role="list" aria-label="Budget by category">
        {categories.map((category) => (
          <Box key={category.id} role="listitem">
            <Group justify="space-between" wrap="nowrap" gap="sm">
              <Text fw={700}>{category.name}</Text>
              <Group gap="sm" wrap="nowrap">
                <Text size="sm" c="dimmed" visibleFrom="xs">
                  {paceWords(category, sampleMonth.gone)}
                </Text>
                <Badge
                  variant={isOverLimit(category) ? 'filled' : 'default'}
                  {...(isOverLimit(category) ? { color: 'coral' } : {})}
                >
                  {usedWords(category)}
                </Badge>
              </Group>
            </Group>
            <PaceBar
              value={Math.min(category.used, 100)}
              pace={sampleMonth.gone}
              label={`${category.name}, ${usedWords(category)}`}
              size="lg"
              {...(isOverLimit(category) ? { color: 'coral' } : {})}
            />
          </Box>
        ))}
      </Stack>
    </Tile>
  );
}

/**
How the year is going on eating out, a mark per month.
*/
export function YearSoFarTile() {
  const monthsUnder = sampleEatingOutYear.filter((mark) => mark.state === 'done').length;
  return (
    <Tile label="How the year is going" hint="Eating out">
      <Group gap="lg" justify="space-between" align="center">
        <Stack gap={0}>
          <Title order={3}>{`${monthsUnder} of 12 months under`}</Title>
          <Text c="dimmed">Coral is a month that went over.</Text>
        </Stack>
        <Box flex={1} miw="60%">
          <MarkRow marks={sampleEatingOutYear} label="Months under the eating out limit" />
        </Box>
      </Group>
    </Tile>
  );
}

/**
What is waiting for a parent's yes.
*/
export function ApprovalsTile() {
  const { waiting, decide } = useMoney();
  return (
    <Tile label="Waiting for a yes" hint="Parents decide">
      {waiting.length === 0 ? (
        <Notice kind="empty" title="Nothing is waiting" />
      ) : (
        <Stack gap="md" role="list" aria-label="Waiting for a yes">
          {waiting.map((approval) => (
            <Flex
              key={approval.id}
              gap="sm"
              role="listitem"
              direction={{ base: 'column', sm: 'row' }}
              align={{ base: 'stretch', sm: 'center' }}
            >
              <Asked approval={approval} />
              <Group gap="sm" wrap="nowrap">
                <Button
                  color="sun"
                  onClick={() => {
                    decide(approval, 'yes');
                  }}
                >
                  Yes
                </Button>
                <Button
                  variant="default"
                  onClick={() => {
                    decide(approval, 'not-now');
                  }}
                >
                  Not now
                </Button>
              </Group>
            </Flex>
          ))}
        </Stack>
      )}
    </Tile>
  );
}

/**
What the parents have answered.
*/
export function DecidedTile() {
  const { decided } = useMoney();
  return (
    <Tile tone="quiet" label="Decided">
      <Stack gap="md" role="list" aria-label="Decided">
        {decided.map((decision) => (
          <Group key={decision.id} gap="sm" wrap="nowrap" role="listitem">
            <Asked approval={decision} />
            <Badge variant={decision.answer === 'yes' ? 'filled' : 'default'}>
              {answerWords[decision.answer]}
            </Badge>
          </Group>
        ))}
      </Stack>
    </Tile>
  );
}

/**
The monthly sit-down, and ticking it off.
*/
export function CheckInTile() {
  const { isCheckedIn, toggleCheckIn } = useMoney();
  return (
    <Tile tone="sun" label="Monthly check-in">
      <Group justify="space-between" gap="md">
        <Stack gap={0}>
          <Title order={4}>{isCheckedIn ? 'Done for this month' : sampleCheckIn.when}</Title>
          <Text>{isCheckedIn ? 'Next one in a month.' : sampleCheckIn.detail}</Text>
        </Stack>
        <Button
          variant="default"
          onClick={() => {
            toggleCheckIn();
          }}
        >
          {isCheckedIn ? 'Undo' : 'We did it'}
        </Button>
      </Group>
    </Tile>
  );
}

/**
Says the bars are made up until the budget is connected.
*/
export function SampleBudgetTile() {
  return (
    <Tile tone="group" name="Sample content notice">
      <Notice
        kind="not-connected"
        title="Sample content"
        detail="These bars are made up until the budget is connected."
      />
    </Tile>
  );
}
