import type { ReactNode } from 'react';
import { Box, Stack } from '@mantine/core';
import { IconPlus } from '@tabler/icons-react';
import type { GoalDetail, GoalTrack } from '@/lib/wire';
import { daysBetween, weekdayName } from '@/lib/dates';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { BigNumber, Button, Icon, pick, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalLog } from '../parts/useGoalLog';
import { inUnits, nounFor, windowNoun } from './goalFacts';
import { Facts } from './Facts';
import { readYear } from './historyFacts';
import { OneGoal } from './OneGoal';
import type { OneGoalSettings } from './oneGoalSettings';
import classes from './oneGoal.module.css';

/**
A word with its first letter capital.
*/
function capital(word: string): string {
  return word.slice(0, 1).toUpperCase() + word.slice(1);
}

const DAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'] as const;

/**
The days a habit on fixed days asks for, from the bit mask: "Mon, Wed, Sat".
*/
function usualDays(mask: number | undefined): string {
  return mask === undefined
    ? ''
    : DAYS.filter((_, index) => (mask & (1 << index)) !== 0).join(', ');
}

/**
What the tile says in big type: how many are left, that it is met, or the ask in words when the goal has no number to reach.
*/
function paceFigure(given: {
  left?: number | undefined;
  isHeld: boolean;
  noun: string;
  fallback: string;
}) {
  const { left, isHeld, noun, fallback } = given;
  if (left === undefined) return <Text kind="strong">{fallback}</Text>;
  if (isHeld) return <BigNumber big="Met" small="for now" />;
  return <BigNumber big={String(left)} small={`${nounFor(left, noun)} to go`.trim()} />;
}

interface PaceViewProperties {
  goal: GoalDetail;
  track: GoalTrack;
  size: TileSize;
  today: string;
  /**
  Logs what the tile's button asks. Left out, there is no button.
  */
  onLog?: () => void;
  /**
  What goes with logging: Undo, who is it, the server's refusal.
  */
  aside?: ReactNode;
  /**
  True while a log is on its way: the button waits.
  */
  isBusy?: boolean;
}

/**
What is still asked this window, how long is left, and the log button; with room, the year against what had come due, the windows hit and the last entry.
*/
export function PaceView({
  goal,
  track,
  size,
  today,
  onLog,
  aside,
  isBusy = false,
}: PaceViewProperties) {
  const { running, ask } = track;
  const left =
    running?.ofMilli === undefined
      ? undefined
      : Math.max(0, Math.ceil((running.ofMilli - running.doneMilli) / 1000));
  const noun = goal.unit.label;
  const days = running ? Math.max(0, daysBetween(today, running.to)) : undefined;
  const by =
    running && days !== undefined
      ? `by ${weekdayName(running.to)}, ${days === 1 ? '1 day' : `${String(days)} days`} left`
      : (ask?.short ?? '');
  const year = readYear(track.series).running.at(-1);
  const marks = (track.record?.marks ?? []).slice(-12);
  const hit = marks.filter((mark) => mark.outcome === 'hit' || mark.outcome === 'caught_up').length;
  const usual = usualDays(goal.weekdays);
  const facts = [
    ...(year?.dueMilli === undefined
      ? []
      : [
          {
            name: 'This year',
            value: `${inUnits(year.doneMilli, goal.unit.decimals)} of ${inUnits(year.dueMilli, goal.unit.decimals)} due`,
          },
        ]),
    ...(marks.length > 0
      ? [
          {
            name: `${capital(windowNoun(goal))}s hit`,
            value: `${String(hit)} of the last ${String(marks.length)}`,
          },
        ]
      : []),
    ...(usual ? [{ name: 'Usual days', value: usual }] : []),
    ...(track.lastLabel ? [{ name: 'Last', value: track.lastLabel }] : []),
  ];
  const isHeld = running?.isMet === true;
  const figure = paceFigure({ left, isHeld, noun, fallback: ask?.short ?? track.standing });
  return (
    <WidgetTile label="Pace" title={`Pace of ${goal.title}`}>
      <Box className={pick(classes, 'body')}>
        <Box className={pick(classes, 'row')} style={{ alignItems: 'stretch' }}>
          <Stack justify="space-between" gap="md" className={pick(classes, 'grow')}>
            {figure}
            <Stack gap={0}>
              <Text kind="strong">{by}</Text>
              {track.pace ? <Text size="sm">{track.pace.text}</Text> : null}
            </Stack>
          </Stack>
          {size === '2x1' && facts.length > 0 ? (
            <Box className={pick(classes, 'grow')}>
              <Facts label="The year" facts={facts} />
            </Box>
          ) : null}
        </Box>
        {onLog ? (
          <Box>
            <Button
              kind="family"
              size="sm"
              leftSection={<Icon of={IconPlus} />}
              loading={isBusy}
              onClick={onLog}
            >
              {ask?.isTickable === true ? 'Tick' : 'Log'}
            </Button>
          </Box>
        ) : null}
        {aside}
      </Box>
    </WidgetTile>
  );
}

/**
The pace tile's body with its Log: the same hook as the goal's tile, so who it is for and a refusal are handled the same.
*/
function PaceLogged({
  goal,
  track,
  size,
  today,
  isArranging,
}: Omit<PaceViewProperties, 'onLog' | 'aside' | 'isBusy'> & { isArranging: boolean }) {
  const log = useGoalLog(goal, track);
  return (
    <PaceView
      goal={goal}
      track={track}
      size={size}
      today={today}
      aside={log.aside}
      {...(!isArranging && log.action
        ? { onLog: log.action.onRun, isBusy: log.action.isBusy }
        : {})}
    />
  );
}

/**
One goal's pace on a board.
*/
export function PaceTile(properties: WidgetProperties<OneGoalSettings>) {
  const { today } = useNow();
  return (
    <OneGoal {...properties} span={properties.size === '2x1' ? 'year' : 'period'}>
      {({ goal, track, isArranging }) => (
        <PaceLogged
          goal={goal}
          track={track}
          size={properties.size}
          today={today}
          isArranging={isArranging}
        />
      )}
    </OneGoal>
  );
}
