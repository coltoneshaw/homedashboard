import { Box, Flex, Group, Stack } from '@mantine/core';
import { useFamily, useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  MarkRow,
  Notice,
  PaceBar,
  PersonAvatar,
  Text,
  Tile,
  tileSpan,
  Title,
} from '@/shared/ds';
import { byAttention, isOver, isUsedUp, stateWords } from './budgetWords';
import { sampleCheckIn } from './moneyFixtures';
import type { Approval } from './moneyFixtures';
import { useMoney } from './moneyStore';
import { useBudget } from './useBudget';

const answerWords = { yes: 'Yes', 'not-now': 'Not now' } as const;

/**
Who asked for something, as a face and the words beside it.
*/
function Asked({ approval }: { approval: Approval }) {
  const { people: family } = useFamily();
  const asker = family.find((person) => person.id === approval.askerId);
  return (
    <Group gap="md" wrap="nowrap" flex={1} miw={0}>
      {asker ? <PersonAvatar name={asker.name} color={asker.color} /> : null}
      <Stack gap={0} miw={0}>
        <Text kind="strong">{approval.what}</Text>
        <Text size="sm" tone="quiet">
          {asker ? `${asker.name} · ${approval.detail}` : approval.detail}
        </Text>
      </Stack>
    </Group>
  );
}

/**
How many categories a tile has room to list, by how many cells tall it is.
*/
const ROWS_SHOWN = [3, 7, 11] as const;

/**
The month's budget as bars against how much of the month has gone: the
categories the server sends whoever is at this screen, the fullest first.
Never an amount: percentages, bars and words only.
*/
export function BudgetTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const room = ROWS_SHOWN[tileSpan(size).rows - 1] ?? ROWS_SHOWN[0];
  return (
    <WidgetTile
      label="This month's budget"
      {...(budget.data && {
        hint: `Day ${budget.data.day} of ${budget.data.days} · the line is today`,
      })}
      query={budget}
      isEmpty={(data) => byAttention(data.categories).length === 0}
      emptyTitle="No budget to show"
      emptyDetail="A parent connects the budget in Admin, and says who sees each part of it under Visibility."
    >
      {(data) => {
        const categories = byAttention(data.categories);
        const over = categories.filter((category) => isOver(category)).length;
        const usedUp = categories.filter((category) => isUsedUp(category)).length;
        const shown = categories.slice(0, room);
        return (
          <>
            <Group gap="xs">
              <Text tone={over > 0 ? 'attention' : 'quiet'} kind="strong">
                {over > 0 ? `${over} over` : 'Nothing over'}
              </Text>
              {usedUp > 0 ? <Text tone="quiet">{`· ${usedUp} used up`}</Text> : null}
            </Group>
            <Stack
              gap="xs"
              flex={1}
              justify="space-between"
              role="list"
              aria-label="Budget by category"
            >
              {shown.map((category) => {
                const state = stateWords(category, data.gone);
                return (
                  <Box key={category.id} role="listitem">
                    <Group justify="space-between" wrap="nowrap" gap="sm">
                      <Text kind="strong">{category.name}</Text>
                      {state ? (
                        <Badge tone={isOver(category) ? 'attention' : 'plain'}>{state}</Badge>
                      ) : null}
                    </Group>
                    <PaceBar
                      value={Math.min(category.percent, 100)}
                      pace={data.gone}
                      label={`${category.name}, ${state ?? `${category.percent}% used`}`}
                      size="lg"
                      {...(isOver(category) ? { color: 'coral' } : {})}
                    />
                  </Box>
                );
              })}
            </Stack>
            {categories.length > shown.length ? (
              <Text size="sm" tone="quiet">
                {`And ${categories.length - shown.length} more`}
              </Text>
            ) : null}
          </>
        );
      }}
    </WidgetTile>
  );
}

/**
Which budget category the year is shown for.
*/
export interface YearSettings {
  /**
  The id of the category it follows, or '' until a parent picks one.
  */
  follow: string;
}

/**
How the year is going on one limit, a mark per month: under it, or over.
*/
export function YearSoFarTile({ settings }: WidgetProperties<YearSettings>) {
  const followed = useFollowed(settings.follow);
  const months = followed?.history ?? [];
  if (!followed || months.length === 0) {
    return (
      <WidgetTile label="How the year is going">
        <Notice
          kind="empty"
          title="Nothing picked yet"
          detail="While arranging, pick which part of the budget this tile follows."
        />
      </WidgetTile>
    );
  }
  const stateOf = (value: number, index: number) => {
    if (index === months.length - 1) return 'now' as const;
    return value > 100 ? ('missed' as const) : ('done' as const);
  };
  const marks = months.map((month, index) => ({
    label: month.label.slice(0, 1),
    state: stateOf(month.value, index),
  }));
  const past = marks.length - 1;
  const monthsUnder = marks.filter((mark) => mark.state === 'done').length;
  return (
    <WidgetTile label="How the year is going" hint={followed.name}>
      <Group gap="lg" justify="space-between" align="center">
        <Stack gap={0}>
          <Title order={3}>{`${monthsUnder} of ${past} months under`}</Title>
          <Text tone="quiet">Coral is a month that went over.</Text>
        </Stack>
        <Box flex={1} miw="60%">
          <MarkRow marks={marks} label={`Months under the limit, ${followed.name}`} />
        </Box>
      </Group>
    </WidgetTile>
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
                  kind="family"
                  onClick={() => {
                    decide(approval, 'yes');
                  }}
                >
                  Yes
                </Button>
                <Button
                  kind="quiet"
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
            <Badge tone={decision.answer === 'yes' ? 'strong' : 'plain'}>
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
          kind="quiet"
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
