import { Box, Grid, Stack } from '@mantine/core';
import {
  sampleAheadDays,
  sampleMonthEvents,
  sampleNow,
  sampleSpans,
  sampleTimeline,
} from '@/features/design/designFixtures';
import { DaySchedule, MonthGrid, Tile, WeekAhead } from '@/shared/ds';

/**
The calendar's three views together, on sample data: today down the left,
the week with its weather across the top right, and the month under it.
Shown as its own screen and full screen from Today.
*/
export function CalendarBoard() {
  return (
    <Grid columns={24} gap="md" align="stretch" flex={1}>
      <Grid.Col span={{ base: 24, lg: 7 }}>
        <Tile label="Today" isRaised>
          <DaySchedule
            date="2026-12-14"
            people={sampleTimeline}
            fromHour={7}
            toHour={21}
            now={10 * 60 + 5}
          />
        </Tile>
      </Grid.Col>
      <Grid.Col span={{ base: 24, lg: 17 }}>
        <Stack gap="md" h="100%">
          <Box>
            <WeekAhead now={sampleNow} days={sampleAheadDays} spans={sampleSpans} maxLines={3} />
          </Box>
          <Tile label="This month">
            <MonthGrid month="2026-12-14" events={sampleMonthEvents} />
          </Tile>
        </Stack>
      </Grid.Col>
    </Grid>
  );
}
