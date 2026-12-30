import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { listSummary } from '@/test/wireFixtures';
import { NewListDialog } from './NewListDialog';

function server() {
  const sent: unknown[] = [];
  stubApi({
    'POST /lists': ({ body }) => {
      sent.push(body);
      return listSummary({ id: 7, name: body.name, hasPage: body.hasPage });
    },
  });
  return sent;
}

describe('NewListDialog', () => {
  it.each([
    {
      name: 'with the defaults',
      pick: [],
      body: { fields: [], isForEveryone: true, whoAdds: 'anyone', isOnPlus: true, hasPage: true },
    },
    {
      name: 'with a store and an amount, off the plus',
      pick: ['Store', 'Amount', 'The plus'],
      body: {
        fields: ['amount', 'label'],
        isForEveryone: true,
        whoAdds: 'anyone',
        isOnPlus: false,
        hasPage: true,
      },
    },
  ])('makes a list $name', async ({ pick, body }) => {
    const sent = server();
    renderUi(<NewListDialog opened onClose={vi.fn()} />);
    await userEvent.type(screen.getByLabelText(/Name/), '  Household ');
    for (const label of pick) await userEvent.click(screen.getByRole('checkbox', { name: label }));
    await userEvent.click(screen.getByRole('button', { name: 'Make the list' }));
    await waitFor(() => {
      expect(sent).toEqual([{ name: 'Household', ...body }]);
    });
  });
});
