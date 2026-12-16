import { Box, Group, Stack } from '@mantine/core';
import { useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, PaceBar, Text, tileSpan, Title } from '@/shared/ds';
import { isOver, isUsedUp, leftWords, monthName, potWords, stateWords } from './budgetWords';
import { useBudget } from './useBudget';

/**
Which category a category tile shows.
*/
export interface CategorySettings {
  /**
  Its id under Admin, Visibility: "money.category.<the budget's own id>".
  */
  category: string;
}

/**
One category, big: a limit as a bar against the day of the month, a pot as
a bar towards its target. The tile for a child's own money on their page.
*/
export function CategoryTile({ settings }: WidgetProperties<CategorySettings>) {
  const budget = useBudget();
  return (
    <WidgetTile
      label="Budget"
      query={budget}
      isEmpty={(data) => data.categories.every((each) => each.id !== settings.category)}
      emptyTitle="Not shown here"
      emptyDetail="A parent says who sees each part of the budget under Admin, Visibility."
    >
      {(data) => {
        const category = data.categories.find((each) => each.id === settings.category);
        if (!category) return null;
        const isPot = category.kind === 'pot';
        const state = isPot ? potWords(category) : stateWords(category, data.gone);
        const left = leftWords(category.percent);
        return (
          <Stack gap="sm" flex={1} justify="center">
            <Group justify="space-between" wrap="nowrap" gap="sm">
              <Title order={3}>{category.name}</Title>
              {state ? (
                <Badge tone={!isPot && isOver(category) ? 'attention' : 'plain'}>{state}</Badge>
              ) : null}
            </Group>
            <PaceBar
              value={Math.min(category.percent, 100)}
              {...(isPot ? {} : { pace: data.gone })}
              label={`${category.name}, ${isPot ? (state ?? '') : left}`}
              size="lg"
              {...(!isPot && isOver(category) ? { color: 'coral' } : {})}
            />
            {/* Said once: the badge says over and used up, this the room left. */}
            {!isPot && category.percent < 100 ? <Text tone="quiet">{left}</Text> : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
What a left-to-spend tile follows.
*/
export interface LeftSettings {
  /**
  The id of a limit it follows: the whole budget (WHOLE_BUDGET), a group, or
  one category. '' is the whole budget too, as a tile saved before it could
  be picked says it.
  */
  follow: string;
}

/**
The whole budget's id, as the server sends it and as a tile follows it.
*/
export const WHOLE_BUDGET = 'money.budget';

/**
How much spending money is left this month, against how much of the month
has gone: the whole budget, or the group or limit a parent picked. Under the
bar, the days the month has left; for a group or the whole budget, how many
of its limits went over and how many are used up.
*/
export function LeftTile({ settings }: WidgetProperties<LeftSettings>) {
  const budget = useBudget();
  const followed = useFollowed(settings.follow);
  const isWhole = settings.follow === '' || settings.follow === WHOLE_BUDGET;
  const name = isWhole ? 'The whole budget' : followed?.name;
  return (
    <WidgetTile
      label="Left to spend"
      {...(name === undefined ? {} : { hint: name })}
      query={budget}
      isEmpty={(data) => (isWhole ? !data.total : !followed)}
      emptyTitle="Nothing to show"
      emptyDetail="A parent says who sees each part of the budget under Admin, Visibility."
    >
      {(data) => {
        const progress = followed?.progress;
        const followedUsed = progress?.kind === 'limit' ? progress.used : 0;
        const used = isWhole ? (data.total?.percent ?? 0) : followedUsed;
        const isGroup = settings.follow.startsWith('money.group.');
        const inside =
          isWhole || isGroup
            ? data.categories.filter(
                (each) => each.kind === 'limit' && (isWhole || each.group === name),
              )
            : [];
        const over = inside.filter((each) => isOver(each)).length;
        const usedUp = inside.filter((each) => isUsedUp(each)).length;
        const daysLeft = data.days - data.day;
        const state = stateWords({ percent: used }, data.gone);
        return (
          <Stack gap="sm" flex={1} justify="center">
            <Group justify="space-between" align="baseline" wrap="nowrap" gap="sm">
              <Title order={2}>{leftWords(used)}</Title>
              {state && state !== 'Over' ? <Badge tone="plain">{state}</Badge> : null}
            </Group>
            <PaceBar
              value={Math.min(used, 100)}
              pace={data.gone}
              label={`${name ?? ''}, ${leftWords(used)}`}
              size="lg"
              {...(used > 100 ? { color: 'coral' } : {})}
            />
            <Text tone="quiet">
              {daysLeft === 0
                ? `The last day of ${monthName(data.month)}`
                : `${daysLeft} ${daysLeft === 1 ? 'day' : 'days'} left in ${monthName(data.month)}`}
            </Text>
            {over + usedUp > 0 ? (
              <Group gap="xs">
                {over > 0 ? <Badge tone="attention">{`${over} over`}</Badge> : null}
                {usedUp > 0 ? <Badge tone="plain">{`${usedUp} used up`}</Badge> : null}
              </Group>
            ) : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
How many pots a tile has room to list, by how many cells tall it is.
*/
const POTS_SHOWN = [2, 5, 8] as const;

/**
The pots being filled (savings, the emergency fund, a debt paid down), each
as a bar towards its target, the nearest first.
*/
export function PotsTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const room = POTS_SHOWN[tileSpan(size).rows - 1] ?? POTS_SHOWN[0];
  return (
    <WidgetTile
      label="Pots"
      query={budget}
      isEmpty={(data) => data.categories.every((each) => each.kind !== 'pot')}
      emptyTitle="No pots to show"
      emptyDetail="A pot is a category with a savings or debt target in the budget app."
    >
      {(data) => {
        const pots = data.categories
          .filter((each) => each.kind === 'pot')
          .toSorted((a, b) => Math.min(b.percent, 100) - Math.min(a.percent, 100));
        const shown = pots.slice(0, room);
        return (
          <Stack gap="sm" flex={1} role="list" aria-label="Pots">
            {shown.map((pot) => (
              <Box key={pot.id} role="listitem">
                <Group justify="space-between" wrap="nowrap" gap="sm">
                  <Text kind="strong">{pot.name}</Text>
                  <Text size="sm" tone="quiet">
                    {potWords(pot)}
                  </Text>
                </Group>
                <PaceBar
                  value={Math.min(pot.percent, 100)}
                  label={`${pot.name}, ${potWords(pot)}`}
                  size="lg"
                />
              </Box>
            ))}
            {pots.length > shown.length ? (
              <Text size="sm" tone="quiet">{`And ${pots.length - shown.length} more`}</Text>
            ) : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
