import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, session } from '@/test/wireFixtures';
import { ArrangeButton } from './ArrangeButton';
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
  widgets: [tile('day', 'Day'), tile('plan', 'Plan'), tile('jobs', 'Jobs')],
});

const evenings = Array.from({ length: 7 }, () => 0b111 << 19);
const placements: readonly Placement[] = [
  { id: 't.day', widget: 't.day', size: '1x1' },
  {
    id: 't.plan',
    widget: 't.plan',
    size: '1x1',
    schedule: { hours: evenings, whileOff: 'closeUp' },
  },
  { id: 't.jobs', widget: 't.jobs', size: '1x1' },
];

function Wall() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('timed', { defaults: placements });
  return (
    <RegistryProvider modules={[module_]}>
      <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
      <Board layout={layout} isArranging={isArranging} />
      {/* The screen's dock, whose place the arrange bar takes. */}
      <div data-dock />
    </RegistryProvider>
  );
}

/**
Noon on Monday 14 December 2026 in Chicago: Plan comes on at 7 PM.
*/
function atNoon(isWide: boolean) {
  const utc = new Date(Date.UTC(2026, 11, 14, 18)).toISOString();
  stubApi({
    'GET /session': () => session({ serverTime: utc, timezone: 'America/Chicago' }),
    'GET /boards/{key}': () => board({ key: 'timed', canArrange: true }),
  });
  if (isWide)
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => ({
        matches: query.includes('min-width'),
        media: query,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      })),
    );
}

const bodies = () => screen.queryAllByText(/ body$/).map((each) => each.textContent);
const bar = () => screen.getByRole('toolbar', { name: 'Arranging' });

describe('Arranging with a tile not showing', () => {
  it.each([
    {
      width: 'wall',
      isWide: true,
      chip: 'Plan · Every day, 7 PM to 10 PM · on at 7 PM',
      pickIt: async (chip: string) => {
        await userEvent.click(within(bar()).getByRole('button', { name: chip }));
      },
    },
    {
      width: 'phone',
      isWide: false,
      chip: '1 not showing',
      pickIt: async (chip: string) => {
        await userEvent.click(within(bar()).getByRole('button', { name: chip }));
        await userEvent.click(
          await screen.findByRole('menuitem', {
            name: 'Plan · Every day, 7 PM to 10 PM · on at 7 PM',
          }),
        );
      },
    },
  ])(
    'on the $width lists it in the bar, moves no tile, and When opens its times',
    async ({ isWide, chip, pickIt }) => {
      atNoon(isWide);
      renderUi(<Wall />);
      await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
      expect(bodies()).toEqual(['Day body', 'Jobs body']);
      expect(within(bar()).getByRole('button', { name: chip })).toBeVisible();

      await pickIt(chip);
      // The line is the name and its times, which a long name never pushes out.
      const line = 'Plan · Every day, 7 PM to 10 PM · on at 7 PM';
      expect(
        within(bar()).getByText(
          (_, element) => element?.tagName === 'P' && element.textContent === line,
        ),
      ).toBeVisible();
      expect(within(bar()).getByRole('button', { name: 'Take Plan off this page' })).toBeVisible();
      expect(within(bar()).queryByRole('button', { name: chip })).not.toBeInTheDocument();

      await userEvent.click(within(bar()).getByRole('button', { name: 'When' }));
      expect(await screen.findByRole('dialog', { name: /When should/ })).toBeVisible();
    },
  );

  it('puts the picked one down with Escape and shows its chip again', async () => {
    atNoon(true);
    renderUi(<Wall />);
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    const chip = 'Plan · Every day, 7 PM to 10 PM · on at 7 PM';
    await userEvent.click(within(bar()).getByRole('button', { name: chip }));
    await userEvent.keyboard('{Escape}');
    expect(within(bar()).queryByRole('button', { name: 'When' })).not.toBeInTheDocument();
    expect(within(bar()).getByRole('button', { name: chip })).toBeVisible();
  });
});
