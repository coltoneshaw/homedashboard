import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GoalTrack } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { goal, goalDetail, goalTrack } from '@/test/wireFixtures';
import { GoalSheetView } from './GoalSheetView';
import { GoalTile } from './GoalTile';

/**
What the server sends for a goal in each state: the chip's words and tone, and
for a goal that is closed or put away, no pace, no running line and no ask.
*/
const stopped = { isStopped: true } as const;

type Sent = Partial<GoalTrack> & { isStopped?: true };

const states: {
  name: string;
  track: Sent;
  chip: string | undefined;
  look: string | undefined;
}[] = [
  {
    name: 'open and on track',
    track: { healthLabel: 'On track', tone: 'calm', health: 'on_track' },
    chip: 'On track',
    look: 'default',
  },
  {
    name: 'open and behind',
    track: { healthLabel: 'Behind', tone: 'alert', health: 'behind' },
    chip: 'Behind',
    look: 'red',
  },
  {
    name: 'open and needing a push',
    track: { healthLabel: 'Needs a push', tone: 'attention', health: 'push' },
    chip: 'Needs a push',
    look: 'coral',
  },
  {
    name: 'closed as reached',
    track: { ...stopped, healthLabel: 'Reached', tone: 'good', health: 'on_track' },
    chip: 'Reached',
    look: 'green',
  },
  {
    name: 'closed as not reached',
    track: { ...stopped, healthLabel: 'Not reached', tone: 'quiet', health: 'none' },
    chip: 'Not reached',
    look: 'default',
  },
  {
    name: 'put away',
    track: { ...stopped, healthLabel: 'Put away', tone: 'quiet', health: 'none' },
    chip: 'Put away',
    look: 'default',
  },
  {
    name: 'dropped, with no chip',
    track: { ...stopped, healthLabel: '', tone: 'quiet', health: 'none' },
    chip: undefined,
    look: undefined,
  },
  {
    name: 'the words Behind with a good tone',
    track: { healthLabel: 'Behind', tone: 'good', health: 'behind' },
    chip: 'Behind',
    look: 'green',
  },
  {
    name: 'a tone this screen does not know',
    track: { healthLabel: 'Special', tone: 'sparkly' as GoalTrack['tone'] },
    chip: 'Special',
    look: 'default',
  },
];

function serve({ isStopped, ...track }: Sent) {
  const base = goal();
  const read = goalTrack(track);
  if (isStopped) {
    delete read.pace;
    delete read.running;
    delete read.ask;
  }
  stubApi({
    ...goalsStubs(),
    'GET /goal-series/{id}': () => goalDetail({ ...base, tracks: [read] }),
  });
}

describe('the chip on a goal, from what the server sends', () => {
  it.each(states)('a tile for a goal $name', async ({ track, chip }) => {
    serve(track);
    renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
    await screen.findByRole('heading', { name: 'Read twelve books' });
    if (chip === undefined) {
      expect(screen.queryByText('On track')).not.toBeInTheDocument();
    } else {
      expect(await screen.findByText(chip)).toBeVisible();
    }
    expect(document.body).not.toHaveTextContent('undefined');
  });

  it.each(states)('the sheet for a goal $name', async ({ track, chip }) => {
    serve(track);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByText('Where it stands');
    if (chip === undefined) {
      expect(screen.queryByText('Behind')).not.toBeInTheDocument();
    } else {
      expect(await screen.findByText(chip)).toBeVisible();
    }
    expect(document.body).not.toHaveTextContent('undefined');
    expect(document.body).not.toHaveTextContent('null');
  });

  it.each(states.filter((each) => each.chip !== undefined))(
    'draws the $chip chip by its tone, not its words',
    async ({ track, chip = '', look }) => {
      serve(track);
      renderUi(<GoalTile settings={{ seriesId: 1 }} size="2x1" />);
      const found = await screen.findByText(chip);
      const badge = found.closest('.mantine-Badge-root');
      expect(badge).not.toBeNull();
      // Same words, other tone: the look follows the tone.
      const style = badge?.getAttribute('style') ?? '';
      if (look === 'default') expect(style).not.toMatch(/red|coral|green/);
      else expect(style).toContain(`--mantine-color-${look}-`);
    },
  );
});
