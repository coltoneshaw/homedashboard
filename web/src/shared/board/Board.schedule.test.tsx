import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { Board } from './Board';
import { resetBoards, useBoardLayout } from './boardStore';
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
  beforeEach(() => {
    resetBoards();
  });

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

  it('keeps every tile while arranging, says its times and shows the day strip', async () => {
    at(7, 30);
    renderUi(<Wall isArranging />);
    expect(await screen.findByText('Mon to Fri, 6 to 9')).toBeVisible();
    expect(screen.getByText('Every day, 19 to 22')).toBeVisible();
    expect(bodies()).toEqual(['Day body', 'Leave body', 'Plan body', 'Jobs body']);
    expect(screen.getByLabelText('The wall today')).toBeVisible();
    expect(screen.getByRole('img', { name: 'Leave, 6 to 9' })).toBeVisible();
    expect(screen.getByRole('img', { name: 'Now' })).toBeVisible();
  });
});
