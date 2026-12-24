import { Stack } from '@mantine/core';
import { Link } from 'react-router';
import { Text, TextLink, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalSeries } from '../api/useGoalSeries';
import { useHasPage } from '../api/useHasPage';
import { YearGrid, YearLegend, YearNumbers } from './YearGrid';

const TRAVEL = '/chores/travel';

/**
A goal's last year, one cell for each window it had, with what each look means and the
numbers under it. It reads the year only while the sheet is open, and says nothing for a goal
the server sends no year for. Time away is a look in the grid, never a list: its page is
Chores' Travel, linked only for a reader who may open it.
*/
export function YearSection({ seriesId }: { seriesId: number }) {
  const series = useGoalSeries(seriesId, 'year');
  const canOpenTravel = useHasPage(TRAVEL);
  return (
    <QueryState query={series} errorTitle="Could not load the year">
      {(goal) => {
        const track = goal.tracks.find((each) => each.year !== undefined);
        const year = track?.year;
        if (!track || !year || year.marks.length === 0) return null;
        return (
          <Tile label="This year">
            <Stack gap="md">
              <YearNumbers
                counts={{
                  streak: track.streak?.count ?? 0,
                  best: track.streak?.best ?? 0,
                  done: year.doneCount,
                  missed: year.missedCount,
                  skippedOrAway: year.skippedCount + year.awayCount,
                }}
              />
              {year.lostStreak ? <Text tone="quiet">{year.lostStreak.label}</Text> : null}
              <YearGrid marks={year.marks} />
              <YearLegend />
              {canOpenTravel && year.awayCount > 0 ? (
                <Text>
                  <TextLink component={Link} to={TRAVEL}>
                    Travel
                  </TextLink>
                </Text>
              ) : null}
            </Stack>
          </Tile>
        );
      }}
    </QueryState>
  );
}
