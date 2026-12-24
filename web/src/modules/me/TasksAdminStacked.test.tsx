import { screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderAdmin } from '@/test/renderUi';
import { task, taskList } from '@/test/wireFixtures';
import { meModule } from './module';

// A phone-wide table: the table's own box is narrower than its columns need.
vi.mock('@/shared/ds/base/useBoxWidth', () => ({
  useBoxWidth: () => ({ ref: () => undefined, width: 300 }),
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
