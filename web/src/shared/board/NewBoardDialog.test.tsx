import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  madeBoard,
  person,
  project,
  projectTemplate,
  projectTemplateDetail,
  templateTile,
} from '@/test/wireFixtures';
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
        projectTemplate({ id: 5, name: 'Our brunch', isSaved: true }),
      ],
    }),
    'GET /projects/templates/{id}': () =>
      projectTemplateDetail({
        tiles: [
          templateTile({ size: '4x3', fromProject: ['listId'], listAt: 0 }),
          templateTile({ widget: 'calendar.day', size: '2x3' }),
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

/**
Types an evening time into the nth time box of the dialog: 0 is Starts, 1 is Ends.
*/
async function evening(nth: number, hour: string) {
  const boxes = screen.getAllByRole('spinbutton');
  const hours = boxes[nth * 2];
  const minutes = boxes[nth * 2 + 1];
  const period = document.querySelectorAll<HTMLInputElement>('[data-am-pm]')[nth];
  if (!hours || !minutes || !period) throw new Error('The time has no boxes');
  await userEvent.type(hours, hour);
  await userEvent.type(minutes, '00');
  await userEvent.click(period);
  await userEvent.keyboard('[KeyP]');
}

async function pickDay() {
  await userEvent.click(screen.getByLabelText(/^The day/));
  await userEvent.click(await screen.findByRole('button', { name: /19 December 2026/ }));
}

async function startFrom(name: string) {
  await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Start from' }), name);
}

describe('NewBoardDialog', () => {
  // The day picker opens on the current month: pin the date so 19 December 2026 is always on screen.
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date('2026-12-10T12:00:00Z'));
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("puts a parent's own templates under Yours, after the ones that come with the app", async () => {
    server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    const start = await screen.findByRole('combobox', { name: 'Start from' });
    await screen.findByRole('option', { name: 'Our brunch' });
    expect(
      within(start)
        .getAllByRole('option')
        .map((each) => each.textContent),
    ).toEqual(['Empty board', 'Hosting friends', 'New bedroom', 'Our brunch']);
    const yours = within(start).getByRole('group', { name: 'Yours' });
    expect(
      within(yours)
        .getAllByRole('option')
        .map((each) => each.textContent),
    ).toEqual(['Our brunch']);
  });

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
    { template: 'Hosting friends', dayLabel: 'The day', hasHours: true },
    { template: 'New bedroom', dayLabel: 'Done by', hasHours: false },
  ])(
    'fills the name from $template, asks for its day as $dayLabel, and hours only with a day',
    async ({ template, dayLabel, hasHours }) => {
      server();
      renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
      await startFrom(template);
      expect(screen.getByLabelText(/Name/)).toHaveValue(template);
      expect(screen.getByText(dayLabel)).toBeInTheDocument();
      expect(screen.queryByText('Starts')).not.toBeInTheDocument();
      await userEvent.click(screen.getByLabelText(new RegExp(`^${dayLabel}`)));
      await userEvent.click(await screen.findByRole('button', { name: /19 December 2026/ }));
      expect(screen.queryByText('Starts') !== null).toBe(hasHours);
      expect(screen.queryByText('Ends') !== null).toBe(hasHours);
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

  it.each([
    {
      name: 'sends its hours when both are typed',
      hours: ['06', '09'],
      startTime: '18:00',
      endTime: '21:00',
    },
    {
      name: 'takes the whole day with no hours',
      hours: [],
      startTime: undefined,
      endTime: undefined,
    },
  ])('$name', async ({ hours, startTime, endTime }) => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('Hosting friends');
    await pickDay();
    for (const [nth, hour] of hours.entries()) await evening(nth, hour);
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent[0]).toEqual({
        route: 'POST /projects',
        body: {
          templateId: 1,
          name: 'Hosting friends',
          day: '2026-12-19',
          personIds: [3, 4],
          isForEveryone: true,
          ...(startTime !== undefined && { startTime, endTime }),
        },
      });
    });
  });

  it("places a saved template's own tiles", async () => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('Our brunch');
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent[1]).toEqual({
        route: 'PUT /boards/hosting-friends',
        body: ['lists.list', 'calendar.day'],
      });
    });
  });

  it('starts a project with no day when none is picked', async () => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('New bedroom');
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    await waitFor(() => {
      expect(sent[0]).toEqual({
        route: 'POST /projects',
        body: { templateId: 2, name: 'New bedroom', personIds: [3, 4], isForEveryone: true },
      });
    });
  });

  it('asks for the end when only the start is typed', async () => {
    const sent = server();
    renderUi(<NewBoardDialog opened onClose={vi.fn()} />);
    await startFrom('Hosting friends');
    await pickDay();
    await evening(0, '06');
    await userEvent.click(screen.getByRole('button', { name: 'Make the board' }));
    expect(await screen.findByText('Ends is needed')).toBeVisible();
    expect(sent).toEqual([]);
  });
});
