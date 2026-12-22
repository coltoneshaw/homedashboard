import { AboutView } from './AboutTile';
import { HistoryView } from './HistoryTile';
import { PaceView } from './PaceTile';
import { PeopleView } from './PeopleTile';
import { previewGoal } from './previewGoal';
import { RecordView } from './RecordTile';
import { StepsView } from './StepsTile';

const track = previewGoal.tracks[0];

/**
The one-goal tiles as the gallery shows them, drawn from a made-up goal.
*/
export function RecordPreview() {
  return track ? <RecordView goal={previewGoal} track={track} size="2x1" /> : null;
}

export function HistoryPreview() {
  return track ? <HistoryView goal={previewGoal} track={track} size="2x1" /> : null;
}

export function PacePreview() {
  return track ? <PaceView goal={previewGoal} track={track} size="1x1" today="2026-12-15" /> : null;
}

export function StepsPreview() {
  return <StepsView goal={previewGoal} size="1x1" today="2026-12-15" />;
}

export function AboutPreview() {
  return <AboutView goal={previewGoal} size="1x1" whose="For the whole family" />;
}

export function PeoplePreview() {
  return track ? (
    <PeopleView
      goal={previewGoal}
      size="1x1"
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
