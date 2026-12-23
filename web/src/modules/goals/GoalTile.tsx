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
import { trackOf } from './parts/trackOf';
import { useGoalLog } from './parts/useGoalLog';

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

interface GoalTileViewProperties {
  goal: Goal;
  track: GoalTrack;
  size: TileSize;
  /**
  What was logged lately, for the largest size.
  */
  entries?: readonly GoalEntry[];
  /**
  Logging on it, left out in the gallery.
  */
  log?: ReturnType<typeof useGoalLog>;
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
function GoalTileView({ goal, track, size, entries = [], log, onOpen }: GoalTileViewProperties) {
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
      isLabelWrapping
      {...(owners.length === 0 ? { hint: 'Family' } : {})}
      status={<GoalStatus track={track} />}
      {...(log?.action ? { actions: [log.action] } : {})}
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
      {log?.aside}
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
              {[entry.note, shortDay(entry.on)].filter((part) => part !== '').join(', ')}
            </Text>
          ))}
        </Stack>
      ) : null}
    </WidgetTile>
  );
}

function Loaded({ goal, size }: { goal: GoalDetail; size: TileSize }) {
  const track = trackOf(goal, undefined);
  return track ? <Drawn goal={goal} track={track} size={size} /> : null;
}

function Drawn({ goal, track, size }: { goal: GoalDetail; track: GoalTrack; size: TileSize }) {
  const frame = useFrame();
  const { open } = useOpenSheet();
  const entries = useGoalEntries(size === '2x2' ? goal.id : undefined);
  const log = useGoalLog(goal, track);
  return (
    <GoalTileView
      goal={goal}
      track={track}
      size={size}
      entries={(entries.data?.entries ?? []).filter((entry) => !entry.isVoided)}
      {...(frame?.isArranging
        ? {}
        : {
            log,
            onOpen: () => {
              open(GOAL_SHEET, String(goal.seriesId));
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
