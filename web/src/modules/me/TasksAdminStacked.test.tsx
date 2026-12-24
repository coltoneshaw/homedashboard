import { screen, within } from '@testing-library/react';
import type * as MantineHooks from '@mantine/hooks';
import { describe, expect, it, vi } from 'vitest';
import { renderAdmin } from '@/test/renderUi';
import { task, taskList } from '@/test/wireFixtures';
import { meModule } from './module';

// A phone-wide table: the table's own box is narrower than its columns need.
vi.mock('@mantine/hooks', async (original) => ({
  ...(await original<typeof MantineHooks>()),
  useElementSize: () => ({ ref: () => undefined, width: 300, height: 0 }),
}));

describe('Admin, Tasks, on a narrow table', () => {
  it('is a card per task with its headings and its Edit and Remove buttons', async () => {
    renderAdmin(meModule, 'tasks', {
      api: {
        'GET /tasks': () =>
          taskList({ items: [task({ id: 5, title: 'Pack the library books', personId: 3 })] }),
      },
    });
    const card = await screen.findByRole('listitem', { name: 'Pack the library books' });
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
    expect(within(card).getAllByRole('term').length).toBeGreaterThan(0);
    expect(within(card).getByRole('button', { name: /^Edit/ })).toBeVisible();
    expect(within(card).getByRole('button', { name: /^Remove/ })).toBeVisible();
  });
});
