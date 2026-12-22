import { Box, Stack } from '@mantine/core';
import type { GoalDetail, GoalTrack } from '@/lib/wire';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, BigNumber, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { inUnits } from './goalFacts';
import { HistoryLine } from './HistoryLine';
import { readYear } from './historyFacts';
import { Facts } from './Facts';
import { OneGoal } from './OneGoal';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

/**
How far the year is from what had come due, as a badge.
*/
function standing(
  ahead: number,
  decimals: number,
): { tone: 'good' | 'attention' | 'plain'; words: string } {
  if (ahead > 0)
    return { tone: 'good', words: `${inUnits(ahead, decimals)} ahead of what came due` };
  if (ahead < 0) {
    return { tone: 'attention', words: `${inUnits(-ahead, decimals)} behind what came due` };
  }
  return { tone: 'plain', words: 'On what came due' };
}

interface HistoryViewProperties {
  goal: GoalDetail;
  track: GoalTrack;
  size: TileSize;
}

/**
A year of one goal as a line against what had come due, and what the year says: the best month, how many months were ahead and the longest gap.
*/
export function HistoryView({ goal, track, size }: HistoryViewProperties) {
  const decimals = goal.unit.decimals;
  const word = goal.unit.label;
  const year = readYear(track.series);
  const now = year.totalMilli;
  const ahead = year.aheadMilli;
  const how = ahead === undefined ? undefined : standing(ahead, decimals);
  const best = year.best
    ? `${year.best.name}, ${inUnits(year.best.gainMilli, decimals)} ${word}`
    : '';
  const monthsAhead = year.months.filter((month) => month.isAhead).length;
  const facts = [
    ...(year.best ? [{ name: 'Best month', value: best }] : []),
    ...(ahead === undefined
      ? []
      : [
          {
            name: 'Ahead of due',
            value: `${String(monthsAhead)} of ${String(year.months.length)} months`,
          },
        ]),
    ...(year.gap
      ? [{ name: 'Longest gap', value: `${String(year.gap.days)} days, in ${year.gap.name}` }]
      : []),
  ];
  const figure = <BigNumber big={inUnits(now, decimals)} small={`${word} this year`} />;
  return (
    <WidgetTile label="Over the year" title={`${goal.title} over the year`}>
      {size === '2x2' ? (
        <Box className={pick(classes, 'body')}>
          <Stack gap="sm">
            {figure}
            {how ? <Badge tone={how.tone}>{how.words}</Badge> : null}
          </Stack>
          <HistoryLine points={year.running} isLabelled />
          <Facts label="The year" facts={facts} />
        </Box>
      ) : (
        <Box className={pick(classes, 'row')} style={{ flex: 1 }}>
          <Stack gap="sm" className={pick(classes, 'grow')}>
            {figure}
            {how ? <Badge tone={how.tone}>{how.words}</Badge> : null}
            {year.best ? <Text size="sm">{`Best month: ${best}`}</Text> : null}
          </Stack>
          <HistoryLine points={year.running} />
        </Box>
      )}
    </WidgetTile>
  );
}

/**
One goal over the year, on a board.
*/
export function HistoryTile(properties: WidgetProperties<OneGoalSettings>) {
  return (
    <OneGoal {...properties} span="year">
      {({ goal, track }) => <HistoryView goal={goal} track={track} size={properties.size} />}
    </OneGoal>
  );
}
