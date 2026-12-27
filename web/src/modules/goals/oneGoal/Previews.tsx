import { useFamily, useFrame, useNow } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { trackOf } from './goalFacts';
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

export function HistoryPreview() {
  const size = useDrawnSize('2x1');
  return track ? <HistoryView goal={previewGoal} track={track} size={size} /> : null;
}

export function PacePreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const shown = useShownGoal(settings);
  const { today } = useNow();
  return shown.track ? (
    <PaceView
      goal={shown.goal}
      track={shown.track}
      size={size}
      today={shown.goal === previewGoal ? '2026-12-15' : today}
    />
  ) : null;
}

export function StepsPreview() {
  const size = useDrawnSize('1x1');
  return <StepsView goal={previewGoal} size={size} today="2026-12-15" />;
}

export function AboutPreview() {
  const size = useDrawnSize('1x1');
  return <AboutView goal={previewGoal} size={size} whose="For the whole family" />;
}

export function PeoplePreview({ settings }: PreviewProperties) {
  const size = useDrawnSize('1x1');
  const { people } = useFamily();
  const listed = useListedGoal(settings.seriesId);
  if (listed !== undefined) {
    const rows = listed.tracks.flatMap((each) => {
      const person = people.find((one) => one.id === each.personId);
      return person === undefined ? [] : { person, track: each };
    });
    return rows.length > 0 ? <PeopleView goal={listed} rows={rows} size={size} /> : null;
  }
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
