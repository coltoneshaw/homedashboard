import { Box, Stack } from '@mantine/core';
import type { Goal, GoalDetail } from '@/lib/wire';
import { useFamily, useFrame, useNow, WidgetTile } from '@/shared/board';
import { BigNumber, pick, Text, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useGoalTypes } from '../api/useGoalTypes';
import { HistoryLine } from './HistoryLine';
import { readYear } from './historyFacts';
import classes from './oneGoal.module.css';
import { inUnits, trackOf, whoseWords, windowNoun } from './goalFacts';
import type { OneGoalSettings } from './oneGoalSettings';
import { useListedGoal } from './oneGoalSettings';
import { AboutView } from './AboutTile';
import { HistoryView } from './HistoryTile';
import { PaceView } from './PaceTile';
import { PeopleView } from './PeopleTile';
import { previewGoal } from './previewGoal';
import { RecordView } from './RecordTile';
import { StepsView } from './StepsTile';

const track = previewGoal.tracks[0];

/**
The size the gallery draws the tile at: the one this card offers, so the picture fits its box.
*/
function useDrawnSize(fallback: TileSize): TileSize {
  return useFrame()?.placement.size ?? fallback;
}

/**
The one-goal tiles as the gallery shows them, drawn from a made-up goal.
*/
interface PreviewProperties {
  settings: OneGoalSettings;
}

/**
The card's own goal from the list the gallery read, or the made-up goal for a card that names none.
*/
function useShownGoal(settings: OneGoalSettings) {
  const goal = useListedGoal(settings.seriesId) ?? previewGoal;
  return { goal, track: trackOf(goal) };
}

export function RecordPreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('2x1');
  const shown = useShownGoal(settings);
  return shown.track ? <RecordView goal={shown.goal} track={shown.track} size={size} /> : null;
}

/**
A listed goal as a detail with what the list does not carry left empty: no why, no steps, no people, no skips.
*/
function asDetail(goal: Goal): GoalDetail {
  return { ...goal, why: '', steps: [], people: [], skips: [] };
}

/**
Over what the list's running total counts: today, this week and so on for a repeating goal, so far for the rest.
*/
function sinceWhen(goal: Goal): string {
  if (goal.frame !== 'repeating') return 'so far';
  const noun = windowNoun(goal);
  return noun === 'day' ? 'today' : `this ${noun}`;
}

/**
A listed goal over the year: its own total so far in its own unit; the line is the sample's shape, so nothing else is read off it.
*/
function ListedHistory({ goal }: { goal: Goal }) {
  const line = track ? readYear(track.series).running : [];
  const running = trackOf(goal)?.running;
  return (
    <WidgetTile label="Over the year" title={`${goal.title} over the year`}>
      <Box className={pick(classes, 'row')} style={{ flex: 1 }}>
        <Stack gap="sm" className={pick(classes, 'grow')}>
          {running ? (
            <BigNumber
              big={inUnits(running.doneMilli, goal.unit.decimals)}
              small={`${goal.unit.label} ${sinceWhen(goal)}`}
            />
          ) : (
            <Text size="sm">{trackOf(goal)?.standing ?? ''}</Text>
          )}
        </Stack>
        <HistoryLine points={line} />
      </Box>
    </WidgetTile>
  );
}

export function HistoryPreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('2x1');
  const listed = useListedGoal(settings.seriesId);
  if (listed !== undefined) return <ListedHistory goal={listed} />;
  return track ? <HistoryView goal={previewGoal} track={track} size={size} /> : null;
}

/**
A listed goal's pace, as of the household's today.
*/
function ListedPace({ goal, size }: { goal: Goal; size: TileSize }) {
  const { today } = useNow();
  const shown = trackOf(goal);
  return shown ? <PaceView goal={goal} track={shown} size={size} today={today} /> : null;
}

export function PacePreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const listed = useListedGoal(settings.seriesId);
  if (listed !== undefined) return <ListedPace goal={listed} size={size} />;
  return track ? (
    <PaceView goal={previewGoal} track={track} size={size} today="2026-12-15" />
  ) : null;
}

export function StepsPreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const listed = useListedGoal(settings.seriesId);
  if (listed !== undefined) {
    return (
      <WidgetTile label="Steps" title={`Steps of ${listed.title}`}>
        <Stack gap="sm">
          <Title order={3}>{listed.title}</Title>
          <Text size="sm">{trackOf(listed)?.standing ?? ''}</Text>
        </Stack>
      </WidgetTile>
    );
  }
  return <StepsView goal={previewGoal} size={size} today="2026-12-15" />;
}

/**
A listed goal described, with its kind from the types and whose it is from the family.
*/
function ListedAbout({ goal, size }: { goal: Goal; size: TileSize }) {
  const types = useGoalTypes();
  const { people } = useFamily();
  return (
    <AboutView
      goal={asDetail(goal)}
      size={size}
      type={types.data?.types.find((type) => type.key === goal.typeKey)}
      whose={whoseWords(goal, people)}
    />
  );
}

export function AboutPreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const listed = useListedGoal(settings.seriesId);
  return listed === undefined ? (
    <AboutView goal={previewGoal} size={size} whose="For the whole family" />
  ) : (
    <ListedAbout goal={listed} size={size} />
  );
}

/**
A listed goal's people, each beside their own track.
*/
function ListedPeople({ goal, size }: { goal: Goal; size: TileSize }) {
  const { people } = useFamily();
  const rows = goal.tracks.flatMap((each) => {
    const person = people.find((one) => one.id === each.personId);
    return person === undefined ? [] : { person, track: each };
  });
  return rows.length > 0 ? <PeopleView goal={goal} rows={rows} size={size} /> : null;
}

export function PeoplePreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const listed = useListedGoal(settings.seriesId);
  if (listed !== undefined) return <ListedPeople goal={listed} size={size} />;
  return track ? (
    <PeopleView
      goal={previewGoal}
      size={size}
      rows={[
        {
          person: { id: 1, name: 'Alex', color: 'blue', isKid: false, hasPin: false, left: 0 },
          track,
        },
        {
          person: { id: 2, name: 'Jo', color: 'pink', isKid: false, hasPin: false, left: 0 },
          track: { ...track, health: 'behind' },
        },
      ]}
    />
  ) : null;
}
