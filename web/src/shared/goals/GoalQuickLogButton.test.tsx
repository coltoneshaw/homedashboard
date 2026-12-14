import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { goalSlice } from '@/test/wireFixtures';
import { GoalQuickLogButton } from './GoalQuickLogButton';

describe('GoalQuickLogButton', () => {
  it('draws nothing for a goal with no quick action', () => {
    stubApi();
    renderUi(<GoalQuickLogButton slice={goalSlice({ actionLabel: '' })} />);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('logs one more, says so, and points at the goal page for undoing it', async () => {
    const posted: string[] = [];
    stubApi({
      'POST /api/v1/goals/4/quick-log': ({ url }) => {
        posted.push(url.pathname);
        return json(goalSlice({ filled: 2, caption: '2 of 3 this week' }));
      },
    });
    const { client } = renderUi(<GoalQuickLogButton slice={goalSlice()} size="lg" />);
    const invalidate = vi.spyOn(client, 'invalidateQueries');

    await userEvent.click(screen.getByRole('button', { name: 'I went for a run' }));
    const note = await screen.findByRole('status');
    expect(note).toHaveTextContent('Logged. Undo on the goal page.');
    expect(note).toHaveAttribute('href', '/goals/4');
    expect(posted).toEqual(['/api/v1/goals/4/quick-log']);
    await waitFor(() => {
      expect(invalidate.mock.calls.map(([filters]) => filters?.queryKey?.[0])).toEqual([
        'goals',
        'today',
        'dashboard',
        'reset',
      ]);
    });
  });

  it("shows the server's sentence when the log is refused", async () => {
    stubApi({
      'POST /api/v1/goals/4/quick-log': () =>
        json({ title: 'Conflict', detail: 'This goal has no quick action.' }, 409),
    });
    renderUi(<GoalQuickLogButton slice={goalSlice()} />);
    await userEvent.click(screen.getByRole('button', { name: 'I went for a run' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('This goal has no quick action.');
  });
});
