import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { board, madeBoard, person, project, projectTemplate } from '@/test/wireFixtures';
import { NewBoardDialog } from './NewBoardDialog';

function server() {
  const sent: { route: string; body: unknown }[] = [];
  stubApi({
    'GET /people': () => ({
      people: [
        person({ id: 3, name: 'Jo', color: '#9be7b8' }),
        person({ id: 4, name: 'Fi', color: '#f9b4c8' }),
      ],
    }),
    'GET /projects/templates': () => ({
      templates: [
        projectTemplate({ notes: ['Hide the good towels'] }),
        projectTemplate({ id: 2, name: 'New bedroom', dayLabel: 'Done by', hasDinner: false }),
      ],
    }),
    'POST /projects': ({ body }) => {
      sent.push({ route: 'POST /projects', body });
      return project({ name: body.name, templateKey: 'hosting' });
    },
    'PUT /boards/{key}': ({ path, body }) => {
      sent.push({
        route: `PUT /boards/${path['key'] ?? ''}`,
        body: body.items.map((tile) => tile.widget),
      });
      return board();
    },
    'POST /made-boards': ({ body }) => {
      sent.push({ route: 'POST /made-boards', body });
      return madeBoard({ name: body.name });
    },
  });
  return sent;
}

async function startFrom(name: string) {
  await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Start from' }), name);
}

describe('NewBoardDialog', () => {
  it('makes an empty board with only a name and who sees it', async () => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await screen.findByRole('combobox', { name: 'Start from' });
    expect(screen.queryByText('Who helps')).not.toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/Name/), ' Garage ');
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { route: 'POST /made-boards', body: { name: 'Garage', everyone: false } },
      ]);
    });
  });

  it.each([
    { template: 'Hosting friends', dayLabel: 'The day' },
    { template: 'New bedroom', dayLabel: 'Done by' },
  ])(
    'fills the name from $template and asks for its day as $dayLabel',
    async ({ template, dayLabel }) => {
      server();
      renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
      await startFrom(template);
      expect(screen.getByLabelText(/Name/)).toHaveValue(template);
      expect(screen.getByText(dayLabel)).toBeInTheDocument();
      expect(screen.getByText('Who helps')).toBeInTheDocument();
      expect(screen.getByRole('combobox', { name: 'Who sees it' })).toHaveDisplayValue(
        'Everyone in the family',
      );
    },
  );

  it('keeps a typed name when the template changes', async () => {
    server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('Hosting friends');
    await userEvent.clear(screen.getByLabelText(/Name/));
    await userEvent.type(screen.getByLabelText(/Name/), 'Game night');
    await startFrom('New bedroom');
    expect(screen.getByLabelText(/Name/)).toHaveValue('Game night');
  });

  it('starts a project with its day and everyone helping but whoever is taken off', async () => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('Hosting friends');
    await userEvent.click(screen.getByLabelText(/^The day/));
    await userEvent.click(await screen.findByRole('button', { name: /19 December 2026/ }));
    const helps = screen.getByRole('group', { name: 'Who helps' });
    expect(within(helps).getByRole('button', { name: 'Fi' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await userEvent.click(within(helps).getByRole('button', { name: 'Jo' }));
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent).toEqual([
        {
          route: 'POST /projects',
          body: {
            templateId: 1,
            name: 'Hosting friends',
            day: '2026-12-19',
            personIds: [4],
            isForEveryone: true,
          },
        },
        {
          route: 'PUT /boards/hosting-friends',
          body: ['lists.list', 'basics.countdown', 'calendar.day', 'meals.tonight', 'basics.note'],
        },
      ]);
    });
  });
});
