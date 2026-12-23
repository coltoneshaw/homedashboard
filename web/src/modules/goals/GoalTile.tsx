import { Group, Stack } from '@mantine/core';
import { IconCircle, IconCircleCheck } from '@tabler/icons-react';
import { useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalDetail, GoalEntry, GoalStep, GoalTrack } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import { Icon, MarkRow, MoreLine, Text } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalEntries } from './api/useGoalEntries';
import { useGoalSeries } from './api/useGoalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { GoalCardContent } from './parts/GoalCard';
import { GoalDrawing } from './parts/GoalDrawing';
import { GoalStatus } from './parts/GoalStatus';
import { trackOrBare } from './parts/trackOf';
import { useGoalLog } from './parts/useGoalLog';

/**
How many rows of steps a tile has room for, the "+N more" line among them.
*/
function stepRows(size: TileSize): number {
  if (size === '1x1') return 1;
  return size === '2x2' ? 8 : 2;
}

/**
A checklist's steps, done ones ticked, as many as the tile has room for and how many are left out.
*/
function StepLines({ steps, most }: { steps: readonly GoalStep[]; most: number }) {
  // What is still to do comes first; the standing line says how many are done.
  const ordered = steps.toSorted((a, b) => Number(a.isDone) - Number(b.isDone));
  // The "+N more" line takes one of the rows. A tile of one row has no room for it and shows the next step only.
  const hasMore = ordered.length > most && most > 1;
  const shown = ordered.slice(0, hasMore ? most - 1 : most);
  return (
    <Stack gap="xs" role="list" aria-label="Steps" miw={0}>
      {shown.map((step) => (
        <Group key={step.id} gap="sm" wrap="nowrap" role="listitem" miw={0}>
          <Icon
            of={step.isDone ? IconCircleCheck : IconCircle}
            tone={step.isDone ? 'active' : 'quiet'}
            label={step.isDone ? 'Done' : 'To do'}
          />
          <Text lineClamp={1} miw={0} flex="1 1 0">
            {step.title}
          </Text>
        </Group>
      ))}
      {hasMore ? <MoreLine count={ordered.length - shown.length} /> : null}
    </Stack>
  );
}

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
  The steps of a checklist goal, drawn in place of a picture.
  */
  steps?: readonly GoalStep[];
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
function GoalTileView({
  goal,
  track,
  size,
  steps,
  entries = [],
  log,
  onOpen,
}: GoalTileViewProperties) {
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
        {steps ? (
          <StepLines steps={steps} most={stepRows(size)} />
        ) : (
          <GoalDrawing
            goal={goal}
            track={track}
            isFilling={size === '1x1'}
            {...(display ? { display } : {})}
            {...(only && owners.length === 1 ? { color: only.color } : {})}
          />
        )}
      </GoalCardContent>
      {size === '1x1' && streak && streak.count > 0 ? (
        <Text size="sm" tone="quiet">
          {`${streak.label} streak`}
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
          {streak && streak.count > 0 ? (
            <Text size="sm" tone="quiet">
              {`${streak.label} streak, best ${String(streak.best)}`}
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
  return <Drawn goal={goal} track={trackOrBare(goal, undefined)} size={size} />;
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
      {...(goal.shape === 'steps' && goal.steps.length > 0 ? { steps: goal.steps } : {})}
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
