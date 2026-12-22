import { Box, Group, Stack } from '@mantine/core';
import { IconFlame } from '@tabler/icons-react';
import type { GoalDetail, GoalMark, GoalTrack } from '@/lib/wire';
import { isoWeekOf, shortDay } from '@/lib/dates';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Badge, BigNumber, Icon, MarkRow, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { counted, inUnits, spanWords, windowNoun } from './goalFacts';
import { FitList } from './FitList';
import { OneGoal } from './OneGoal';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

const outcomeStates = {
  hit: 'done',
  missed: 'missed',
  caught_up: 'caughtUp',
  left_out: 'leftOut',
  skipped: 'skipped',
} as const;

const outcomeBadges = {
  hit: { tone: 'good', words: 'Hit' },
  caught_up: { tone: 'good', words: 'Caught up' },
  missed: { tone: 'attention', words: 'Missed' },
  left_out: { tone: 'plain', words: 'Left out' },
  skipped: { tone: 'plain', words: 'Skipped' },
} as const;

/**
How many windows the tile reads, and how many it lists at its size.
*/
const SHOWN = 12;
const LISTED = 8;

/**
What a window is called in a box and in a list: its week of the year for a week, else the dates.
*/
function nameOf(mark: GoalMark, noun: string): string {
  return noun === 'week' ? `Week ${String(isoWeekOf(mark.from))}` : mark.label;
}

function letterOf(mark: GoalMark, noun: string): string {
  if (noun === 'week') return String(isoWeekOf(mark.from));
  if (noun === 'day') return String(Number(mark.from.slice(8)));
  return shortDay(mark.from).slice(0, 3);
}

/**
Which windows were missed, in a line.
*/
function missedWords(missed: readonly GoalMark[], noun: string): string {
  return missed.length === 0
    ? `No ${noun} missed`
    : `Missed ${missed.map((mark) => nameOf(mark, noun).toLowerCase()).join(' and ')}`;
}

interface RecordViewProperties {
  goal: GoalDetail;
  track: GoalTrack;
  size: TileSize;
}

/**
The last windows of a goal as marks, how many were hit, the streak, and at the large size a line for each window.
*/
export function RecordView({ goal, track, size }: RecordViewProperties) {
  const noun = windowNoun(goal);
  const marks = (track.record?.marks ?? []).slice(-SHOWN);
  const hit = marks.filter((mark) => mark.outcome === 'hit' || mark.outcome === 'caught_up').length;
  const streak = track.streak;
  const missed = marks.filter((mark) => mark.outcome === 'missed');
  const running = track.running;
  const isDone = running?.ofMilli !== undefined;
  return (
    <WidgetTile label="Record" title={`Record of ${goal.title}`}>
      <Box className={pick(classes, 'body')}>
        <MarkRow
          label={`Last ${noun}s`}
          marks={marks.map((mark) => ({
            label: letterOf(mark, noun),
            state: outcomeStates[mark.outcome],
          }))}
        />
        <Box className={pick(classes, 'row')}>
          <BigNumber big={String(hit)} small={`of ${String(marks.length)} ${noun}s hit`} />
          {streak ? (
            <Stack gap={0} align="flex-end">
              <Group gap="xs" wrap="nowrap">
                <Icon of={IconFlame} tone={streak.count > 0 ? 'active' : 'quiet'} />
                <Text kind="strong">
                  {streak.count > 0 ? `${counted(streak.count, `${noun}s`)} in a row` : 'No streak'}
                </Text>
              </Group>
              <Text size="sm" tone="quiet">{`best ${String(streak.best)}`}</Text>
            </Stack>
          ) : null}
        </Box>
        {size === '2x2' ? (
          <FitList label="Windows">
            {running ? (
              <li>
                <span className={pick(classes, 'cols')}>
                  <Text kind="strong">{`This ${noun}`}</Text>
                  <Text tone="quiet">{spanWords(running.from, running.to)}</Text>
                  <Group gap="md" wrap="nowrap">
                    {isDone ? (
                      <Text kind="strong">
                        {`${inUnits(running.doneMilli, goal.unit.decimals)} of ${inUnits(running.ofMilli ?? 0, goal.unit.decimals)}`}
                      </Text>
                    ) : null}
                    <Badge tone={running.isMet ? 'good' : 'plain'}>
                      {running.isMet ? 'Met' : 'Going'}
                    </Badge>
                  </Group>
                </span>
              </li>
            ) : null}
            {marks
              .slice(-LISTED)
              .toReversed()
              .map((mark) => (
                <li key={mark.from}>
                  <span className={pick(classes, 'cols')}>
                    <Text kind="strong">{nameOf(mark, noun)}</Text>
                    <Text tone="quiet">{spanWords(mark.from, mark.to)}</Text>
                    <Badge tone={outcomeBadges[mark.outcome].tone}>
                      {outcomeBadges[mark.outcome].words}
                    </Badge>
                  </span>
                </li>
              ))}
          </FitList>
        ) : (
          <Text size="sm">{missedWords(missed, noun)}</Text>
        )}
      </Box>
    </WidgetTile>
  );
}

/**
The record of one goal on a board.
*/
export function RecordTile(properties: WidgetProperties<OneGoalSettings>) {
  return (
    <OneGoal {...properties}>
      {({ goal, track }) => <RecordView goal={goal} track={track} size={properties.size} />}
    </OneGoal>
  );
}
