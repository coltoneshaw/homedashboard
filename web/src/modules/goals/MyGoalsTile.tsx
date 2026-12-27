import { Box, Group, Stack } from '@mantine/core';
import { MoreForParentsLine, useFamily, useFrame, useOpenSheet, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import type { Goal, GoalRollup } from '@/lib/wire';
import {
  Badge,
  countOf,
  Figure,
  MoreLine,
  PressRow,
  Text,
  Title,
  pick,
  useFitting,
} from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalList } from './api/useGoalList';
import { GOAL_SHEET } from './goalsBoard';
import classes from './MyGoalsTile.module.css';
import { GoalDrawing } from './parts/GoalDrawing';
import { isBlank } from './parts/drawingOf';
import { LogButton } from './parts/LogButton';
import { previewGoal } from './parts/previewGoal';
import { trackOf } from './parts/trackOf';

/**
Whether a size lists goals at all; a 1x1 counts them instead.
*/
function isListed(size: TileSize): boolean {
  return size !== '1x1';
}

const rollupTones = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
} as const satisfies Record<GoalRollup['tone'], string>;

interface MyGoalsViewProperties {
  goals: readonly Goal[];
  rollup: GoalRollup;
  personId: number | undefined;
  size: TileSize;
  /**
  Opens a goal full screen. Left out where nothing opens, as in the gallery.
  */
  onOpen?: (goal: Goal) => void;
  /**
  Draws a Log button on each goal. Left out in the gallery, which asks the server for nothing.
  */
  isLoggable?: boolean;
}

function GoalRow({
  goal,
  personId,
  onOpen,
  isLoggable = false,
}: {
  goal: Goal;
  personId: number | undefined;
  onOpen?: (goal: Goal) => void;
  isLoggable?: boolean;
}) {
  const track = trackOf(goal, personId);
  const detail = [track?.standing, track?.ask?.short].filter(Boolean).join(' · ');
  const text = (
    <Stack gap={0}>
      <Text kind="strong" lineClamp={2}>
        {goal.title}
      </Text>
      {detail === '' ? null : (
        <Text size="sm" tone="quiet">
          <Figure>{detail}</Figure>
        </Text>
      )}
    </Stack>
  );
  const row = onOpen ? (
    <PressRow
      isTall
      className={pick(classes, 'row')}
      aria-label={`Open ${goal.title}`}
      onClick={() => {
        onOpen(goal);
      }}
    >
      {text}
    </PressRow>
  ) : (
    <Box className={pick(classes, 'row')}>{text}</Box>
  );
  return isLoggable && track ? (
    <Group gap="sm" wrap="nowrap" align="flex-start">
      <Box flex="1 1 0" miw={0}>
        {row}
      </Box>
      <LogButton goal={goal} track={track} />
    </Group>
  ) : (
    row
  );
}

function BigRow({
  goal,
  personId,
  onOpen,
  isLoggable = false,
}: {
  goal: Goal;
  personId: number | undefined;
  onOpen?: (goal: Goal) => void;
  isLoggable?: boolean;
}) {
  const { people } = useFamily();
  const track = trackOf(goal, personId);
  const owner = people.find(
    (person) => goal.ownerIds.length === 1 && person.id === goal.ownerIds[0],
  );
  return (
    <Stack gap="xs" className={pick(classes, 'big')}>
      <GoalRow
        goal={goal}
        personId={personId}
        isLoggable={isLoggable}
        {...(onOpen ? { onOpen } : {})}
      />
      {track && !isBlank(goal, track) ? (
        <Box className={pick(classes, 'drawing')}>
          <GoalDrawing
            goal={goal}
            track={track}
            size="sm"
            {...(owner ? { color: owner.color } : {})}
          />
        </Box>
      ) : null}
    </Stack>
  );
}

/**
A person's goals at the tile's size: 1x1 counts them and says how they stand
and what is next; 2x1 lists them, a row each with how far and what is asked;
2x2 gives each its own drawing. Also what the gallery shows, with made-up goals.
*/
export function MyGoalsView({
  goals,
  rollup,
  personId,
  size,
  onOpen,
  isLoggable = false,
}: MyGoalsViewProperties) {
  if (!isListed(size)) {
    const tracks = goals.flatMap((goal) => {
      const track = trackOf(goal, personId);
      return track ? [track] : [];
    });
    const streak = tracks
      .flatMap((track) => (track.streak ? [track.streak] : []))
      .toSorted((a, b) => b.count - a.count)[0];
    const next = tracks.find((track) => track.ask)?.ask;
    return (
      <Stack gap="sm">
        <Title order={2}>
          <Figure>{countOf(goals.length, 'goal')}</Figure>
        </Title>
        {rollup.label === '' ? null : (
          <Group>
            <Badge tone={rollupTones[rollup.tone]}>{rollup.label}</Badge>
          </Group>
        )}
        {streak ? (
          <Text size="sm">
            <Figure>{streak.label}</Figure>
          </Text>
        ) : null}
        {next ? (
          <Stack gap={0}>
            <Text size="sm" tone="quiet">
              Next
            </Text>
            <Text kind="strong">
              <Figure>{next.short}</Figure>
            </Text>
          </Stack>
        ) : null}
      </Stack>
    );
  }
  return (
    <Listed goals={goals} personId={personId} size={size} isLoggable={isLoggable} onOpen={onOpen} />
  );
}

/**
The goals that fit the tile, whole rows, and how many were left out.
*/
function Listed({
  goals,
  personId,
  size,
  isLoggable,
  onOpen,
}: {
  goals: readonly Goal[];
  personId: number | undefined;
  size: TileSize;
  isLoggable: boolean;
  onOpen: ((goal: Goal) => void) | undefined;
}) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    goals.map((goal) => `${goal.id}:${goal.title}`).join('|'),
  );
  const inside = goals.slice(0, shown ?? goals.length);
  const more = goals.length - inside.length;
  const Row = size === '2x1' ? GoalRow : BigRow;
  return (
    <Stack
      ref={ref}
      gap="sm"
      className={pick(classes, 'goals')}
      flex={1}
      mih={0}
      style={{ overflow: 'hidden' }}
    >
      {inside.map((goal) => (
        <Row
          key={goal.id}
          goal={goal}
          personId={personId}
          isLoggable={isLoggable}
          {...(onOpen ? { onOpen } : {})}
        />
      ))}
      {more > 0 ? <MoreLine count={more} /> : null}
    </Stack>
  );
}

/**
One person's goals as a tile. The server sends the ones this reader may see
and says when it left some out for the parents.
*/
export function MyGoalsFor({ personId, size }: { personId: number; size: TileSize }) {
  const { people } = useFamily();
  const { open } = useOpenSheet();
  const query = useGoalList({ state: 'active', personId });
  const name = people.find((person) => person.id === personId)?.name;
  return (
    <WidgetTile
      label={name === undefined ? 'My goals' : `${name}'s goals`}
      title="My goals"
      query={query}
      isEmpty={(list) => list.goals.length === 0 && !list.isMoreForParents}
      emptyTitle="No goals yet"
    >
      {(list) => (
        <>
          <MyGoalsView
            goals={list.goals}
            rollup={list.rollup}
            personId={personId}
            size={size}
            isLoggable
            onOpen={(goal) => {
              open(GOAL_SHEET, String(goal.seriesId));
            }}
          />
          {/* A 1x1 has no room for it, unless the goals shown are none: then nothing else gives the way to the PIN. */}
          <MoreForParentsLine
            isMore={list.isMoreForParents && (size !== '1x1' || list.goals.length === 0)}
          />
        </>
      )}
    </WidgetTile>
  );
}

/**
The goals of the person a board is for.
*/
export function MyGoalsTile({ size }: WidgetProperties<Record<string, never>>) {
  const personId = useFrame()?.personId;
  return personId === undefined ? null : <MyGoalsFor personId={personId} size={size} />;
}

/**
The gallery's drawing of the tile: made-up goals, never the family's own.
*/
export function MyGoalsPreview() {
  const rollup: GoalRollup = {
    counts: { onTrack: 3, push: 0, behind: 0, over: 0, none: 0 },
    worst: 'on_track',
    label: 'All on track',
    tone: 'good',
    parts: [],
    goalsOpen: 3,
    goalsDone: 0,
    paused: 0,
    gone: 0,
    byGoal: { paused: 0, gone: 0, done: 0, over: 0, behind: 0, push: 0, onTrack: 3, none: 0 },
  };
  return (
    <WidgetTile label="My goals">
      <MyGoalsView goals={[previewGoal]} rollup={rollup} personId={undefined} size="2x1" />
    </WidgetTile>
  );
}
