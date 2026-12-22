import { Stack } from '@mantine/core';
import { useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalDetail, GoalEntry, GoalTrack } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import { MarkRow, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalEntries } from './api/useGoalEntries';
import { useGoalSeries } from './api/useGoalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { GoalCardContent } from './parts/GoalCard';
import { GoalDrawing } from './parts/GoalDrawing';
import { GoalStatus } from './parts/GoalStatus';

/**
The tile's drawing for its size: the usual picture of the goal when small, the days of the window when there is room.
*/
function displayFor(goal: Goal, size: TileSize): string | undefined {
  return size !== '1x1' && goal.drawings.includes('days') ? 'days' : undefined;
}

const outcomeStates = {
  hit: 'done',
  missed: 'missed',
  caught_up: 'caughtUp',
  left_out: 'leftOut',
  skipped: 'skipped',
} as const;

/**
The number a tile shows: the reader's own when the goal is tracked by each, else the first.
*/
function trackOf(goal: Goal, personId: number | undefined): GoalTrack | undefined {
  return goal.tracks.find((track) => track.personId === personId) ?? goal.tracks[0];
}

interface GoalTileViewProperties {
  goal: Goal;
  track: GoalTrack;
  size: TileSize;
  /**
  What was logged lately, for the largest size.
  */
  entries?: readonly GoalEntry[];
  /**
  Opens the goal full screen.
  */
  onOpen?: () => void;
}

/**
A goal drawn as a tile at its size: 1x1 is the status, the title, how far
and the streak; 2x1 adds the days of the window and what is still asked;
2x2 adds the last windows, the last entries and the best streak. Also what
the gallery shows, with made-up content.
*/
export function GoalTileView({ goal, track, size, entries = [], onOpen }: GoalTileViewProperties) {
  const { people } = useFamily();
  const owners = people.filter((person) => goal.ownerIds.includes(person.id));
  const [only] = owners;
  const display = displayFor(goal, size);
  const streak = track.streak;
  const marks = track.record?.marks ?? [];
  return (
    <WidgetTile
      label={goal.containerPath.at(-1)?.name ?? ''}
      title={goal.title}
      {...(owners.length === 0 ? { hint: 'Family' } : {})}
      status={<GoalStatus track={track} />}
    >
      <GoalCardContent
        title={goal.title}
        owners={owners}
        {...(size === '1x1' || display ? {} : { standing: track.standing })}
        {...(onOpen ? { onOpen } : {})}
      >
        <GoalDrawing
          goal={goal}
          track={track}
          isFilling={size === '1x1'}
          {...(display ? { display } : {})}
          {...(only && owners.length === 1 ? { color: only.color } : {})}
        />
      </GoalCardContent>
      {size === '1x1' && streak ? (
        <Text size="sm" tone="quiet">
          {streak.label}
        </Text>
      ) : null}
      {size === '1x1' ? null : (
        <Stack gap="xs">
          {display ? <Text size="sm">{track.standing}</Text> : null}
          {track.ask ? (
            <Text size="sm" tone="quiet">
              {track.ask.short}
            </Text>
          ) : null}
          {streak ? (
            <Text size="sm" tone="quiet">
              {`${streak.label}, best ${String(streak.best)}`}
            </Text>
          ) : null}
        </Stack>
      )}
      {size === '2x2' ? (
        <Stack gap="sm">
          {marks.length > 0 ? (
            <MarkRow
              label="Recent windows"
              marks={marks.map((mark) => ({
                label: '',
                state: outcomeStates[mark.outcome],
              }))}
              variant="pills"
            />
          ) : null}
          {entries.slice(0, 5).map((entry) => (
            <Text key={entry.id} size="sm">
              {`${entry.note === '' ? goal.shortTitle : entry.note}, ${shortDay(entry.on)}`}
            </Text>
          ))}
        </Stack>
      ) : null}
    </WidgetTile>
  );
}

function Loaded({ goal, size }: { goal: GoalDetail; size: TileSize }) {
  const frame = useFrame();
  const { open } = useOpenSheet();
  const entries = useGoalEntries(size === '2x2' ? goal.id : undefined);
  const track = trackOf(goal, undefined);
  if (!track) return null;
  return (
    <GoalTileView
      goal={goal}
      track={track}
      size={size}
      entries={(entries.data?.entries ?? []).filter((entry) => !entry.isVoided)}
      {...(frame?.isArranging
        ? {}
        : {
            onOpen: () => {
              open(GOAL_SHEET, String(goal.id));
            },
          })}
    />
  );
}

/**
One goal on a board, read as its series so the tile carries on when the goal repeats. A tap opens it full screen.
*/
export function GoalTile({ settings, size }: WidgetProperties<{ seriesId: number }>) {
  const query = useGoalSeries(settings.seriesId > 0 ? settings.seriesId : undefined);
  return settings.seriesId <= 0 ? null : (
    <QueryState query={query}>{(goal) => <Loaded goal={goal} size={size} />}</QueryState>
  );
}
