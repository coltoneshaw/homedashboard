import { Box, Grid, Stack } from '@mantine/core';
import { DayView, MonthTile, WeekView } from './CalendarTiles';

/**
The calendar's three views together: today down the left, the week across
the top right, and the month under it. It is what the calendar's sheet
shows, full screen, from any board.
*/
export function CalendarBoard() {
  return (
    <Grid columns={24} gap="md" align="stretch" flex={1}>
      <Grid.Col span={{ base: 24, lg: 7 }}>
        <DayView isOpenable={false} />
      </Grid.Col>
      <Grid.Col span={{ base: 24, lg: 17 }}>
        <Stack gap="md" h="100%">
          <Box>
            <WeekView isOpenable={false} maxLines={3} />
          </Box>
          <MonthTile />
        </Stack>
      </Grid.Col>
    </Grid>
  );
}
