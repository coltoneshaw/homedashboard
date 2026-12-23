import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { goalContainer, goalContainerList } from '@/test/wireFixtures';
import { goalsModule } from './module';

describe('YearPage', () => {
  it('shows the year and the parts of life under it', async () => {
    renderModule(goalsModule, { at: '/goals/year', api: goalsStubs() });
    expect(await screen.findByText('Read more')).toBeVisible();
    expect(screen.getByText('Keep moving')).toBeVisible();
  });

  it('says how each part stands', async () => {
    renderModule(goalsModule, { at: '/goals/year', api: goalsStubs() });
    await screen.findByText('Keep moving');
    expect(screen.getAllByText(/on track/i).length).toBeGreaterThan(0);
  });

  it('draws the note the year carries and leaves out a question it has none of', async () => {
    const list = goalContainerList();
    const [top] = list.containers;
    renderModule(goalsModule, {
      at: '/goals/year',
      api: {
        ...goalsStubs(),
        'GET /goal-containers': () => ({
          ...list,
          containers: [
            { ...(top ?? goalContainer()), note: 'Be deliberate.' },
            ...list.containers.slice(1),
          ],
        }),
      },
    });
    expect(await screen.findByText('Be deliberate.')).toBeVisible();
    expect(screen.queryByText('Our guiding question')).not.toBeInTheDocument();
  });

  it('says so when the year cannot load', async () => {
    renderModule(goalsModule, {
      at: '/goals/year',
      api: { ...goalsStubs(), 'GET /goal-containers': () => refuse(500, 'Nothing here') },
    });
    expect(await screen.findByText('Could not load the year')).toBeVisible();
  });

  it('says so when the goals cannot load, not a year with none', async () => {
    renderModule(goalsModule, {
      at: '/goals/year',
      api: { ...goalsStubs(), 'GET /goals': () => refuse(500, 'Nothing here') },
    });
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });

  it('lists the goals of each part under it', async () => {
    renderModule(goalsModule, { at: '/goals/year', api: goalsStubs() });
    expect(await screen.findByText('Read more')).toBeVisible();
    expect(await screen.findAllByText('Read twelve books')).not.toHaveLength(0);
  });

  it('opens a goal from its row, and draws the year name as a plain label', async () => {
    renderModule(goalsModule, { at: '/goals/year', api: goalsStubs() });
    const rows = await screen.findAllByRole('button', { name: 'Open Read twelve books' });
    expect(rows.length).toBeGreaterThan(0);
    expect(screen.queryByRole('button', { name: /^Our year/ })).not.toBeInTheDocument();
  });
});
