import { Box, Group, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { useNow, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Panel, Sheet, Text, Title } from '@/shared/ds';
import { daySpan, weekOf, weekdayShortDay } from '@/lib/dates';
import { QueryState } from '@/shared/ui/QueryState';
import { DINNER_SHEET } from './mealsBoard';
import { usePlan } from './usePlan';

/**
The week's seven dinners, Monday to Sunday, full screen. A dinner with a recipe opens, as
Dinner tonight does.
*/
export function WeekSheet({ subject, onClose }: SheetProperties) {
  const { today } = useNow();
  const { open } = useOpenSheet();
  // Its subject is a day of the week to show: the week the screen was on.
  const plan = usePlan(subject ?? today);
  const week = weekOf(subject ?? today);
  const title = week.includes(today)
    ? 'Dinners this week'
    : `Dinners, ${daySpan(week[0] ?? '', week[6] ?? '')}`;
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title={title}>
      <QueryState query={plan} errorTitle="Could not load the week's dinners">
        {(days) => (
          <Stack gap="sm">
            {days.map((day) => {
              const isTonight = day.date === today;
              const title = day.planned ? day.title : undefined;
              const row = (
                <Panel
                  kind={title ? (isTonight ? 'accent' : 'lane') : 'outlined'}
                  radius="sm"
                  px="md"
                  py="sm"
                >
                  <Group gap="md" wrap="nowrap" align="baseline">
                    <Title order={5} miw="11ch">
                      {isTonight ? 'Tonight' : weekdayShortDay(day.date)}
                    </Title>
                    <Text kind="strong" flex={1} miw={0} {...(title ? {} : { tone: 'quiet' })}>
                      {title ?? 'Not planned yet'}
                    </Text>
                  </Group>
                </Panel>
              );
              return day.recipeId === undefined ? (
                <Box key={day.date}>{row}</Box>
              ) : (
                <UnstyledButton
                  key={day.date}
                  onClick={() => {
                    open(DINNER_SHEET, day.date);
                  }}
                >
                  {row}
                  {/* The name is what is on screen, then what a tap does. */}
                  <VisuallyHidden> Open the dinner</VisuallyHidden>
                </UnstyledButton>
              );
            })}
          </Stack>
        )}
      </QueryState>
    </Sheet>
  );
}
