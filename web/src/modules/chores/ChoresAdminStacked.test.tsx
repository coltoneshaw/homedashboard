import { screen, within } from '@testing-library/react';
import type * as MantineHooks from '@mantine/hooks';
import { describe, expect, it, vi } from 'vitest';
import { renderAdmin } from '@/test/renderUi';
import { choreJob, choreJobs, choreTicks, starRules } from '@/test/wireFixtures';
import { choresModule } from './module';

// A phone-wide table: the table's own box is narrower than its columns need.
vi.mock('@mantine/hooks', async (original) => ({
  ...(await original<typeof MantineHooks>()),
  useElementSize: () => ({ ref: () => undefined, width: 300, height: 0 }),
}));

describe('Admin, Chores, on a narrow table', () => {
  it('is a card per job with its headings and its Edit and Remove buttons', async () => {
    renderAdmin(choresModule, 'chores', {
      api: {
        'GET /chores/jobs': () =>
          choreJobs({ jobs: [choreJob({ id: 10, title: 'Feed the cat' })] }),
        'GET /chores/ticks': () => choreTicks({ ticks: [] }),
        'GET /stars/rules': () => starRules(),
      },
    });
    const card = await screen.findByRole('listitem', { name: 'Feed the cat' });
    expect(within(card).getAllByRole('term').length).toBeGreaterThan(0);
    expect(within(card).getByRole('button', { name: 'Edit Feed the cat' })).toBeVisible();
    expect(within(card).getByRole('button', { name: 'Remove Feed the cat' })).toBeVisible();
  });
});
