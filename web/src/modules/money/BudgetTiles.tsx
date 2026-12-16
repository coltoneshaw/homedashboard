import { Box, Group, Stack } from '@mantine/core';
import { useFollowed, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, PaceBar, Text, tileSpan, Title } from '@/shared/ds';
import { isOverLimit, leftWords, paceWords, potWords, usedWords } from './budgetWords';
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
        const words = isPot ? potWords(category) : leftWords(category.percent);
        return (
          <Stack gap="sm" flex={1} justify="center">
            <Group justify="space-between" wrap="nowrap" gap="sm">
              <Title order={3}>{category.name}</Title>
              <Badge tone={!isPot && isOverLimit(category) ? 'attention' : 'plain'}>
                {isPot ? potWords(category) : usedWords(category)}
              </Badge>
            </Group>
            <PaceBar
              value={Math.min(category.percent, 100)}
              {...(isPot ? {} : { pace: data.gone })}
              label={`${category.name}, ${words}`}
              size="lg"
              {...(!isPot && isOverLimit(category) ? { color: 'coral' } : {})}
            />
            <Text tone="quiet">
              {isPot ? words : `${words} · ${paceWords(category, data.gone)}`}
            </Text>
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
  The id of a limit it follows (a group, or one category), or '' for the
  whole budget.
  */
  follow: string;
}

/**
How much spending money is left this month, against how much of the month
has gone: the whole budget, or the group or limit a parent picked.
*/
export function LeftTile({ settings }: WidgetProperties<LeftSettings>) {
  const budget = useBudget();
  const followed = useFollowed(settings.follow);
  return (
    <WidgetTile
      label="Left to spend"
      query={budget}
      isEmpty={(data) => (settings.follow === '' ? !data.total : !followed)}
      emptyTitle="Nothing to show"
      emptyDetail="A parent says who sees each part of the budget under Admin, Visibility."
    >
      {(data) => {
        const progress = followed?.progress;
        const followedUsed = progress?.kind === 'limit' ? progress.used : 0;
        const used = settings.follow === '' ? (data.total?.percent ?? 0) : followedUsed;
        const name = settings.follow === '' ? 'The whole budget' : (followed?.name ?? '');
        return (
          <Stack gap="xs" flex={1} justify="center">
            <Title order={2}>{leftWords(used)}</Title>
            <PaceBar
              value={Math.min(used, 100)}
              pace={data.gone}
              label={`${name}, ${leftWords(used)}`}
              size="lg"
              {...(used >= 100 ? { color: 'coral' } : {})}
            />
            <Text tone="quiet">{`${name} · ${paceWords({ percent: used }, data.gone)}`}</Text>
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
