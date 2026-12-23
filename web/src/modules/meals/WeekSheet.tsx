import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { useNow, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Panel, Sheet, Text, Title } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';
import { DINNER_SHEET } from './mealsBoard';
import { mealDaysFrom } from './mealsFixtures';
import { useDinnerPlan } from './useDinnerPlan';

/**
The seven dinners from tonight, full screen. A dinner opens its recipe, as
Dinner tonight does. Planning arrives with the Meals section's server, so a
day with none only says so.
*/
export function WeekSheet({ subject, onClose }: SheetProperties) {
  const { today } = useNow();
  const { open } = useOpenSheet();
  const plan = useDinnerPlan();
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Dinners this week">
      <Stack gap="sm">
        {mealDaysFrom(today).map((slot) => {
          const isTonight = slot.date === today;
          const title = 'meal' in slot ? slot.meal.title : plan.planned[slot.date]?.title;
          const row = (
            <Panel
              kind={title ? (isTonight ? 'accent' : 'lane') : 'dashed'}
              radius="sm"
              px="md"
              py="sm"
            >
              <Group gap="md" wrap="nowrap" align="baseline">
                <Title order={5} miw="11ch">
                  {isTonight ? 'Tonight' : weekdayShortDay(slot.date)}
                </Title>
                <Text kind="strong" flex={1} miw={0} {...(title ? {} : { tone: 'quiet' })}>
                  {title ?? 'Not planned'}
                </Text>
              </Group>
            </Panel>
          );
          // Only a dinner with a recipe opens: one picked from the list has none yet.
          return 'meal' in slot ? (
            <UnstyledButton
              key={slot.date}
              aria-label={`Open ${slot.meal.title}`}
              onClick={() => {
                open(DINNER_SHEET, slot.recipeDate);
              }}
            >
              {row}
            </UnstyledButton>
          ) : (
            <Box key={slot.date}>{row}</Box>
          );
        })}
      </Stack>
    </Sheet>
  );
}
