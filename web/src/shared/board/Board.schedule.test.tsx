import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import type { ShownState } from '@/lib/wire';
import { board, boardItem, outputAsk, session, showWhen, shownState } from '@/test/wireFixtures';
import { Board } from './Board';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

const tile = (id: string, name: string) =>
  defineWidget({
    id: `t.${id}`,
    name,
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => (
      <WidgetTile label={name}>
        <Text>{`${name} body`}</Text>
      </WidgetTile>
    ),
  });

const module_ = defineModule({
  id: 't',
  name: 'T',
  widgets: [tile('day', 'Day'), tile('leave', 'Leave'), tile('plan', 'Plan'), tile('jobs', 'Jobs')],
});

const MORNING = 0b111 << 6;
const EVENING = 0b111 << 19;
const mornings = [MORNING, MORNING, MORNING, MORNING, MORNING, 0, 0];
const evenings = Array.from({ length: 7 }, () => EVENING);
const placements: readonly Placement[] = [
  { id: 't.day', widget: 't.day', size: '1x1' },
  {
    id: 't.leave',
    widget: 't.leave',
    size: '1x1',
    schedule: {
      hours: mornings,
      whileOff: 'replace',
      replaceWith: 't.plan',
    },
  },
  {
    id: 't.plan',
    widget: 't.plan',
    size: '1x1',
    schedule: { hours: evenings, whileOff: 'closeUp' },
  },
  { id: 't.jobs', widget: 't.jobs', size: '1x1' },
];

function Wall({ isArranging = false }: { isArranging?: boolean }) {
  const layout = useBoardLayout('timed', { defaults: placements });
  return (
    <RegistryProvider modules={[module_]}>
      <Board layout={layout} isArranging={isArranging} />
    </RegistryProvider>
  );
}

/**
The wall at a Chicago clock time on Monday 14 December 2026 (UTC-6).
*/
function at(hour: number, minute = 0) {
  const utc = new Date(Date.UTC(2026, 11, 14, hour + 6, minute)).toISOString();
  stubApi({ 'GET /session': () => session({ serverTime: utc, timezone: 'America/Chicago' }) });
}

const bodies = () => screen.queryAllByText(/ body$/).map((each) => each.textContent);

describe('Board with times', () => {
  it('shows the morning tile and lets the others fill the space', async () => {
    at(7, 30);
    renderUi(<Wall />);
    await screen.findByText('Leave body');
    expect(bodies()).toEqual(['Day body', 'Leave body', 'Jobs body']);
  });

  it('puts the named tile in its place in the evening', async () => {
    at(19, 30);
    renderUi(<Wall />);
    await screen.findByText('Plan body');
    expect(bodies()).toEqual(['Day body', 'Plan body', 'Jobs body']);
  });

  it('shows neither in the middle of the day', async () => {
    at(12);
    renderUi(<Wall />);
    await screen.findByText('Day body');
    expect(bodies()).toEqual(['Day body', 'Jobs body']);
  });

  it('keeps every tile while arranging and says its times, and opens no day strip by itself', async () => {
    at(7, 30);
    renderUi(<Wall isArranging />);
    expect(await screen.findByText('Mon to Fri, 6 AM to 9 AM')).toBeVisible();
    expect(screen.getByText('Every day, 7 PM to 10 PM')).toBeVisible();
    expect(bodies()).toEqual(['Day body', 'Leave body', 'Plan body', 'Jobs body']);
    expect(screen.queryByRole('img', { name: 'Now' })).not.toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

const jobsDone = showWhen({ ask: outputAsk({ key: 'chores.jobs_done' }) });

/**
Noon on the Monday, with the board as the server keeps it: Jobs shows only when a number says so.
*/
function saved(shown: ShownState) {
  const utc = new Date(Date.UTC(2026, 11, 14, 18)).toISOString();
  stubApi({
    'GET /session': () => session({ serverTime: utc, timezone: 'America/Chicago' }),
    'GET /boards/{key}': () =>
      board({
        key: 'timed',
        isArranged: true,
        items: [
          boardItem({ id: 't.day', widget: 't.day', size: '1x1' }),
          boardItem({
            id: 't.jobs',
            widget: 't.jobs',
            size: '1x1',
            showWhen: jobsDone,
            shown,
          }),
        ],
      }),
  });
}

describe("Board with the server's answer", () => {
  it.each([
    { state: 'hidden', want: ['Day body'] },
    { state: 'shown', want: ['Day body', 'Jobs body'] },
    { state: 'unknown', want: ['Day body', 'Jobs body'] },
  ] as const)('a $state answer shows $want', async ({ state, want }) => {
    saved(shownState({ state }));
    renderUi(<Wall />);
    await screen.findByText('Day body');
    expect(bodies()).toEqual(want);
  });

  it.each([
    { shown: { state: 'hidden' }, words: 'Hidden now' },
    { shown: { state: 'unknown', reason: 'failed' }, words: 'Number failed' },
    { shown: { state: 'unknown' }, words: 'No answer' },
  ] as const)(
    'keeps the tile while arranging, with an icon that opens $words',
    async ({ shown, words }) => {
      saved(shown);
      renderUi(<Wall isArranging />);
      const icon = await screen.findByRole('button', { name: words });
      expect(bodies()).toEqual(['Day body', 'Jobs body']);
      await userEvent.click(icon);
      const dialog = await screen.findByRole('dialog', { name: 'When should this show?' });
      expect(within(dialog).getByText(words)).toBeVisible();
    },
  );

  it('has no icon for a yes while arranging', async () => {
    saved(shownState({ state: 'shown' }));
    renderUi(<Wall isArranging />);
    await screen.findByText('Jobs body');
    expect(screen.queryByRole('button', { name: /Hidden now|No answer/ })).not.toBeInTheDocument();
  });
});
