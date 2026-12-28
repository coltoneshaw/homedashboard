import { Group, Stack, VisuallyHidden } from '@mantine/core';
import { useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalDetail, GoalEntry, GoalStep, GoalTrack } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import { BigNumber, MarkRow, Text } from '@/shared/ds';
import { formatQuantity } from '@/lib/quantity';
import type { TileSize } from '@/shared/ds';
import { useGoalEntries } from './api/useGoalEntries';
import { useGoalSeries } from './api/useGoalSeries';
import { GOAL_SHEET } from './goalsBoard';
import { Fit } from './Fit';
import { GoalCardContent } from './parts/GoalCard';
import { GoalDrawing } from './parts/GoalDrawing';
import { chosenDrawing, isBlank } from './parts/drawingOf';
import { GoalStatus } from './parts/GoalStatus';
import { StepLines } from './parts/StepLines';
import { trackOrBare } from './parts/trackOf';
import { useGoalLog } from './parts/useGoalLog';
import { ownersOf } from './parts/owners';

/**
The tile's drawing for its size: the usual picture of the goal when small, the days of the window when there is room.
*/
function displayFor(goal: Goal, size: TileSize): string | undefined {
  return size !== '1x1' && goal.drawings.includes('days') ? 'days' : undefined;
}

/**
The one figure a child can read from across the room, in the server's numbers:
"11" beside "of 12 books". None for a checklist, a countdown, a money or
percent goal drawn as its number (that drawing writes the $ or %), or a goal
the server sends no amounts for. Any other goal drawn as its number shows this
figure in place of its drawing, on the same line as every other tile's.
*/
function figureOf(goal: Goal, track: GoalTrack) {
  if (
    goal.shape === 'steps' ||
    goal.shape === 'date' ||
    (goal.drawings[0] === 'number' &&
      (goal.unit.kind === 'money' || goal.unit.kind === 'percent')) ||
    track.amounts?.currentMilli === undefined
  ) {
    return undefined;
  }
  const amounts = track.amounts;
  return (
    <BigNumber
      big={formatQuantity(amounts.currentMilli, 0)}
      small={amounts.beside ?? ''}
      layout="beside"
    />
  );
}

/**
A tile says nothing while a goal is simply on track: its word shows only when
it asks something (a push, behind, paused, not started) or says it is done.
*/
function isQuiet(track: GoalTrack): boolean {
  return track.health === 'on_track' && track.healthLabel === 'On track';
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
  const owners = ownersOf(goal, people);
  const [only] = owners;
  const display = displayFor(goal, size);
  const streak = track.streak;
  const marks = track.record?.marks ?? [];
  // How many levels a bigger tile can give way by.
  const biggest = size === '2x2' ? 3 : 2;
  const figure = figureOf(goal, track);
  const hasStreak = Boolean(streak && streak.count > 0);
  // On a small tile the streak sits beside the figure, so the day squares keep their size.
  const isStreakBeside = hasStreak && figure !== undefined;
  const streakLine = (
    <Text size="sm" tone="quiet">
      {streak?.label}
    </Text>
  );
  // The steps of a checklist, or the goal's drawing, filling what is left of a small tile.
  const picture = (isFilling: boolean) => {
    if (steps) return <StepLines steps={steps} {...(onOpen ? { onMore: onOpen } : {})} />;
    if (isBlank(goal, track, display)) return null;
    if (figure && chosenDrawing(goal, display) === 'number') return null;
    return (
      <GoalDrawing
        goal={goal}
        track={track}
        isFilling={isFilling}
        {...(display ? { display } : {})}
        {...(only && owners.length === 1 ? { color: only.color } : {})}
      />
    );
  };
  return (
    <WidgetTile
      label=""
      title={goal.title}
      {...(goal.audience === 'household' ? { hint: 'Family' } : {})}
      status={isQuiet(track) ? null : <GoalStatus track={track} />}
      {...(log?.action ? { actions: [log.action] } : {})}
    >
      {size === '1x1' ? (
        // A small tile drops its streak when there is no room for it; the
        // drawing fills what is left and shrinks with it, and keeps its room
        // before the title does: the title holds to one line (the tile opens
        // it whole) so the drawing stays. When even that would be cut, the
        // goal's number says where it stands in one line; then the title
        // stands alone, whole over two lines, its number still said to a
        // screen reader; and last, in the least room, it holds to one line.
        <Fit max={5}>
          {(level) => (
            <Stack gap="xs" flex="1 0 auto" miw={0}>
              <GoalCardContent
                title={goal.title}
                owners={owners}
                isTitleShort={level === 3 || level === 0}
                {...(onOpen ? { onOpen } : {})}
              >
                {isStreakBeside && level >= 3 ? (
                  <Group justify="space-between" align="flex-end" wrap="nowrap" gap="xs" miw={0}>
                    {figure}
                    {level >= 5 ? streakLine : null}
                  </Group>
                ) : null}
                {!isStreakBeside && level >= 3 ? figure : null}
                {steps && level >= 3 ? (
                  <Text size="sm" tone="quiet">
                    {track.standing}
                  </Text>
                ) : null}
                {level >= 3 ? picture(true) : null}
                {level === 2 ? (
                  <Text kind="strong" size="sm">
                    {track.standing}
                  </Text>
                ) : null}
                {level < 2 ? <VisuallyHidden>{track.standing}</VisuallyHidden> : null}
              </GoalCardContent>
              {hasStreak && !isStreakBeside && level >= 5 ? streakLine : null}
            </Stack>
          )}
        </Fit>
      ) : (
        // A bigger tile gives way from the bottom: the history first, then the
        // lines under the drawing, then the standing line, so its drawing keeps
        // its room. A checklist is its standing and its steps: the steps show
        // as many as fit and count the rest; when not one step fits it is the
        // standing alone, never a cut count line, and last the title alone.
        <Fit max={steps ? 2 : biggest + 1}>
          {(shown) => {
            const level = shown - 1;
            // What is drawn under the title: a checklist's steps need a level more.
            const hasPicture = level >= (steps ? 1 : 0);
            const hasStanding = level >= (steps ? 0 : 1);
            return (
              <Stack gap={size === '2x1' ? 'xs' : 'md'} flex={steps ? '1 1 0' : '1 0 auto'} miw={0}>
                <GoalCardContent
                  title={goal.title}
                  owners={owners}
                  {...(display || !hasStanding || (hasPicture && figure)
                    ? {}
                    : { standing: track.standing })}
                  {...(onOpen ? { onOpen } : {})}
                >
                  {hasPicture ? figure : null}
                  {hasPicture ? picture(false) : null}
                  {hasPicture || hasStanding ? null : (
                    <VisuallyHidden>{track.standing}</VisuallyHidden>
                  )}
                </GoalCardContent>
                {level >= 2 ? (
                  <Stack gap="xs">
                    {display ? <Text size="sm">{track.standing}</Text> : null}
                    {track.ask ? (
                      <Text size="sm" tone="quiet">
                        {track.ask.short}
                      </Text>
                    ) : null}
                    {streak && streak.count > 0 ? (
                      <Text size="sm" tone="quiet">
                        {`${streak.label}, best ${String(streak.best)}`}
                      </Text>
                    ) : null}
                  </Stack>
                ) : null}
                {level >= 3 ? (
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
              </Stack>
            );
          }}
        </Fit>
      )}
      {log?.aside}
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
