import { Box } from '@mantine/core';
import { pick } from '@/shared/ds';
import classes from './CalendarBoard.module.css';
import { DayView, MonthTile, WeekView } from './CalendarTiles';

/**
The calendar's three views together: today down the left, the week across
the top right, and the month under it. It is what the calendar's sheet
shows, full screen, from any board.
*/
export function CalendarBoard() {
  return (
    <Box className={pick(classes, 'board')}>
      <Box className={pick(classes, 'day')}>
        <DayView isOpenable={false} hasSteps />
      </Box>
      <Box className={pick(classes, 'right')}>
        <Box>
          <WeekView isOpenable={false} hasSteps maxLines={3} />
        </Box>
        <Box className={pick(classes, 'month')}>
          <MonthTile />
        </Box>
      </Box>
    </Box>
  );
}
