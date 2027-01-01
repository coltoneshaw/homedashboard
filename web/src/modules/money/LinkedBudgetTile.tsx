import { Box, Group, Stack } from '@mantine/core';
import type { WidgetProperties } from '@/shared/board';
import { WidgetTile } from '@/shared/board';
import { limitFill, Notice, PaceBar, Text, Title } from '@/shared/ds';
import { Cents } from './amounts';
import type { LinkedBudgetSettings } from './linkedBudget';
import { linkedBudgetFacts } from './linkedBudget';
import classes from './LinkedBudgetTile.module.css';
import { useMoneyCategory } from './useMoneyCategory';

/**
One Money category a project links to: what is left of its limit, or what a
pot holds of its target, with a bar and what was spent.
*/
export function LinkedBudgetTile({ settings }: WidgetProperties<LinkedBudgetSettings>) {
  const category = useMoneyCategory(settings.ref);
  if (settings.ref === '') {
    return (
      <WidgetTile label="Budget" owner="family" isLight>
        <Notice kind="empty" title="No budget" />
      </WidgetTile>
    );
  }
  return (
    <WidgetTile label="Budget" owner="family" isLight query={category}>
      {(data) => {
        const facts = linkedBudgetFacts(data);
        return (
          <Stack gap="md" flex={1} justify="space-between">
            <Group justify="space-between" align="baseline" wrap="nowrap">
              <Group gap="xs" align="baseline" wrap="nowrap">
                <Title order={1} isHeading={false} phone="bigNumber" className={classes['big']}>
                  <Cents cents={facts.bigCents} />
                </Title>
                <Text className={classes['mid']}>{facts.word}</Text>
              </Group>
              {facts.ofCents === undefined ? null : (
                <Text className={classes['mid']}>
                  of <Cents cents={facts.ofCents} />
                </Text>
              )}
            </Group>
            {facts.percent === undefined ? null : (
              <Box className={classes['bar']}>
                <PaceBar
                  weight="band"
                  value={Math.min(facts.percent, 100)}
                  scale={100}
                  color={limitFill(data.kind === 'pot' ? 0 : facts.percent)}
                  label={`${data.name}: ${facts.percent} percent of its ${data.kind === 'pot' ? 'target' : 'budget'}`}
                />
              </Box>
            )}
            <Group justify="space-between" wrap="nowrap">
              {facts.spentCents === undefined ? (
                <span />
              ) : (
                <Text className={classes['mid']}>
                  <Cents cents={facts.spentCents} /> spent
                </Text>
              )}
              <Text className={classes['mid']} tone="quiet">
                {data.name}
              </Text>
            </Group>
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
