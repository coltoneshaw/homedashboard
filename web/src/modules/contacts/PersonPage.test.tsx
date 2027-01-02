import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  listDetail,
  listItem,
  peopleContact,
  peopleDate,
  peopleNextDate,
  peopleTouch,
} from '@/test/wireFixtures';
import { refuse } from '@/test/renderUi';
import { renderModule } from '@/test/renderModule';
import { contactsModule } from './module';

const rose = peopleContact({
  id: 1,
  name: 'Grandma Rose',
  who: "Jo's mother",
  likes: 'Lemon cake, black tea',
  allergies: 'nuts',
  dates: [
    peopleDate({ id: 1, kind: 'birthday', month: 1, day: 3, year: 1950 }),
    peopleDate({ id: 2, kind: 'anniversary', month: 6, day: 12, year: 1972 }),
  ],
  next: peopleNextDate({ dateId: 1, date: '2027-01-03', daysAway: 1, years: 77 }),
});

const project = (id: number, name: string, isOver: boolean, day?: string) => ({
  projectId: id,
  name,
  isOver,
  page: `/projects/${String(id)}`,
  ...(day !== undefined && { day }),
});

describe('PersonPage', () => {
  it('shows who they are, their next date, food and dates', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      api: { 'GET /contacts/{id}': () => rose },
    });
    expect(await screen.findByRole('heading', { name: 'Grandma Rose' })).toBeInTheDocument();
    expect(screen.getByText("Jo's mother")).toBeInTheDocument();
    expect(screen.getByText('Birthday tomorrow, turns 77')).toBeInTheDocument();
    expect(screen.getByText('Likes Lemon cake, black tea')).toBeInTheDocument();
    expect(screen.getByText('No nuts')).toBeInTheDocument();
    expect(screen.getByText('Birthday Jan 3')).toBeInTheDocument();
    expect(screen.getByText('Anniversary Jun 12')).toBeInTheDocument();
  });

  it('puts the next date first in About', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      api: {
        'GET /contacts/{id}': () => ({
          ...rose,
          dates: rose.dates.toReversed(),
        }),
      },
    });
    const first = await screen.findByText('Birthday Jan 3');
    const second = screen.getByText('Anniversary Jun 12');
    expect(first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('says plainly when the person is not there', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      api: { 'GET /contacts/{id}': () => refuse(404, 'No such contact') },
    });
    expect(await screen.findByText('Could not find this person')).toBeInTheDocument();
  });

  it('gives a parent Keep in touch and logs a call and a visit', async () => {
    const sent: unknown[] = [];
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, touch: peopleTouch() }),
        'POST /contacts/{id}/touches': ({ body }) => {
          sent.push(body);
          return { ...rose, touch: peopleTouch() };
        },
      },
    });
    expect(await screen.findByText('Keep in touch')).toBeInTheDocument();
    expect(screen.getByText('Every 4 weeks.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Called' }));
    await userEvent.click(screen.getByRole('button', { name: 'Saw them' }));
    await waitFor(() => {
      expect(sent).toEqual([{ kind: 'call' }, { kind: 'visit' }]);
    });
  });

  it('shows gift ideas, a given one with its day, and adds one for a parent', async () => {
    const sent: unknown[] = [];
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, giftListId: 9 }),
        'GET /lists/{id}': () =>
          listDetail({
            id: 9,
            items: [
              listItem({ id: 1, name: 'Tea tin' }),
              listItem({ id: 2, name: 'Scarf', isDone: true, doneOn: '2026-12-25' }),
            ],
          }),
        'POST /contacts/{id}/gifts': ({ body }) => {
          sent.push(body);
          return { ...rose, giftListId: 9 };
        },
      },
    });
    expect(await screen.findByText('Tea tin')).toBeInTheDocument();
    expect(screen.getByText('Given Dec 25')).toBeInTheDocument();
    expect(screen.getByText('1 idea')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Add gift idea' }));
    await userEvent.type(screen.getByRole('textbox', { name: 'Gift idea' }), 'Gloves');
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Add gift idea' }),
    );
    await waitFor(() => {
      expect(sent).toEqual([{ name: 'Gloves' }]);
    });
  });

  it('draws gift ideas read-only for a reader who may not change them', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'kid',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, giftListId: 9 }),
        'GET /lists/{id}': () =>
          listDetail({
            id: 9,
            items: [listItem({ id: 1, name: 'Tea tin', canTick: false, canRemove: false })],
          }),
      },
    });
    expect(await screen.findByText('Tea tin')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Remove Tea tin' })).not.toBeInTheDocument();
    expect(screen.getByRole('checkbox', { name: /Tea tin/ })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('shows a refusal when a gift cannot be ticked, and no hint on an empty list', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, giftListId: 9 }),
        'GET /lists/{id}': () =>
          listDetail({ id: 9, items: [listItem({ id: 1, name: 'Tea tin' })] }),
        'PUT /lists/{id}/items/{itemId}/done': () => refuse(403, 'Not yours to tick'),
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Tea tin/ }));
    expect(await screen.findByText('Not yours to tick')).toBeInTheDocument();
  });

  it('says nothing of ideas given when the list is empty', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, giftListId: 9 }),
        'GET /lists/{id}': () => listDetail({ id: 9, items: [] }),
      },
    });
    await screen.findByText('Gift ideas');
    await waitFor(() => {
      expect(screen.queryByText('All given')).not.toBeInTheDocument();
    });
  });

  it('shows why a call was not saved', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => ({ ...rose, touch: peopleTouch() }),
        'POST /contacts/{id}/touches': () => refuse(422, 'That day is in the future'),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Called' }));
    expect(await screen.findByText('That day is in the future')).toBeInTheDocument();
  });

  it('gives a kid no Keep in touch and no buttons', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'kid',
      api: { 'GET /contacts/{id}': () => rose },
    });
    await screen.findByRole('heading', { name: 'Grandma Rose' });
    expect(screen.queryByText('Keep in touch')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Called' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Saw them' })).not.toBeInTheDocument();
  });

  it('shows no Details row when the server sent none', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'kid',
      api: { 'GET /contacts/{id}': () => rose },
    });
    await screen.findByRole('heading', { name: 'Grandma Rose' });
    expect(screen.queryByRole('button', { name: /Details/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
  });

  it('shows the private part to a parent and saves a change', async () => {
    const sent: unknown[] = [];
    const withDetails = { ...rose, details: { phone: '555-0100', notes: 'Call after 10' } };
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => withDetails,
        'PUT /contacts/{id}/details': ({ body }) => {
          sent.push(body);
          return withDetails;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /Details/ }));
    const box = within(await screen.findByRole('dialog'));
    expect(box.getByText('555-0100')).toBeInTheDocument();
    expect(box.getAllByText('Not set')).toHaveLength(2);
    await userEvent.click(box.getByRole('button', { name: 'Edit details' }));
    await userEvent.type(box.getByLabelText('Email'), 'rose@example.com');
    await userEvent.click(box.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { phone: '555-0100', email: 'rose@example.com', address: '', notes: 'Call after 10' },
      ]);
    });
  });

  describe('Coming to', () => {
    it.each([
      [
        'a going project with a day',
        [project(1, 'Supper club', false, '2027-01-09')],
        'Supper club · Sat, Jan 9 · Coming',
      ],
      ['a project with no day', [project(2, 'Picnic', false)], 'Picnic · Coming'],
      [
        'an over project',
        [project(3, 'Reunion', true, '2026-12-20')],
        'Reunion · Sun, Dec 20 · Came',
      ],
    ])('shows %s as a link to its page', async (_name, projects, words) => {
      renderModule(contactsModule, {
        at: '/people/1',
        api: { 'GET /contacts/{id}': () => ({ ...rose, projects }) },
      });
      const link = await screen.findByRole('link', { name: words });
      expect(link).toHaveAttribute('href', projects[0]?.page);
    });

    it('shows nothing when there are none', async () => {
      renderModule(contactsModule, { at: '/people/1', api: { 'GET /contacts/{id}': () => rose } });
      await screen.findByRole('heading', { name: 'Grandma Rose' });
      expect(screen.queryByText('Coming to')).not.toBeInTheDocument();
    });

    it('keeps whole rows and says how many more', async () => {
      const many = Array.from({ length: 6 }, (_, index) =>
        project(index + 1, `Party ${String(index + 1)}`, false),
      );
      renderModule(contactsModule, {
        at: '/people/1',
        api: { 'GET /contacts/{id}': () => ({ ...rose, projects: many }) },
      });
      expect(await screen.findByText('+3 more')).toBeInTheDocument();
      expect(screen.getAllByRole('link', { name: /Party/ })).toHaveLength(3);
    });
  });
});
