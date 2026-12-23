import { useFrame } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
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
export function RecordPreview() {
  const size = useDrawnSize('2x1');
  return track ? <RecordView goal={previewGoal} track={track} size={size} /> : null;
}

export function HistoryPreview() {
  const size = useDrawnSize('2x1');
  return track ? <HistoryView goal={previewGoal} track={track} size={size} /> : null;
}

export function PacePreview() {
  const size = useDrawnSize('1x1');
  return track ? (
    <PaceView goal={previewGoal} track={track} size={size} today="2026-12-15" />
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

export function PeoplePreview() {
  const size = useDrawnSize('1x1');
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
