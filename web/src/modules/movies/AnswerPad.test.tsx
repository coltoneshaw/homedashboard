import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { FilmDetail } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { filmDetail, session } from '@/test/wireFixtures';
import { moviesModule } from './module';

const sheet = '/movies?sheet=movies.film&subject=101';
const yesName = 'Yes to The Night Kite';
const noName = 'Not this one for The Night Kite';
const waiting = filmDetail({
  state: 'waiting',
  seerrStatus: 'pendingApproval',
  askedBy: 3,
  canAnswer: true,
});
const coming = filmDetail({ state: 'coming', seerrStatus: 'approved', askedBy: 3 });

type Who = 'wall' | 'parent';

/*
The server wants a parent's PIN for the answer: at a bare wall, or when the
parent's sign-in ran out. Alex's PIN is 4821. Once a right PIN is given the
parent is signed in, so a later answer needs no PIN.
*/
function lapsed(who: Who, failure?: () => Response) {
  const sent: (string | null)[] = [];
  let film: FilmDetail = waiting;
  let isSignedIn = false;
  renderModule(moviesModule, {
    at: sheet,
    who,
    api: {
      'GET /movies/films/{id}': () => film,
      'POST /session/pin': () => {
        isSignedIn = true;
        return session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
      },
      'POST /movies/films/{id}/yes': ({ headers }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.push(pin);
        if (isSignedIn) {
          film = coming;
          return film;
        }
        if (failure) return failure();
        if (pin === null) return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
        if (pin === '4821') {
          isSignedIn = true;
          film = coming;
          return film;
        }
        return refuse(401, 'Wrong PIN. 3 tries left.');
      },
    },
  });
  return sent;
}

async function tap(pad: HTMLElement, pin: string) {
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
  await userEvent.click(within(pad).getByRole('button', { name: 'OK' }));
}

async function press() {
  await userEvent.click(await screen.findByRole('button', { name: yesName }));
  return screen.findByRole('dialog', { name: "Parent's PIN" });
}

function cross(pad: HTMLElement) {
  const button = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
  if (!button) throw new Error('the pad has no cross');
  return button;
}

const asking: { at: string; who: Who }[] = [
  { at: 'a bare wall', who: 'wall' },
  { at: "a parent's lapsed sign-in", who: 'parent' },
];

describe("Yes, when the server wants a parent's PIN", () => {
  it.each(asking)(
    'at $at: a right PIN sends the answer again with it and the film moves',
    async ({ who }) => {
      const sent = lapsed(who);
      const pad = await press();
      await tap(pad, '4821');
      expect(await screen.findByText('On its way.')).toBeVisible();
      expect(sent).toEqual([null, '4821']);
      expect(screen.queryByText('Could not answer')).toBeNull();
    },
  );

  it.each(asking)(
    "at $at: a wrong PIN shows the server's words on the pad and the film stays waiting",
    async ({ who }) => {
      const sent = lapsed(who);
      const pad = await press();
      await tap(pad, '1111');
      expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
      expect(sent).toEqual([null, '1111']);
      expect(screen.getByText('Waiting for a parent.')).toBeVisible();
    },
  );

  it.each(asking)(
    'at $at: Cancel sends nothing more, keeps the buttons and says nothing',
    async ({ who }) => {
      const sent = lapsed(who);
      const pad = await press();
      await userEvent.click(cross(pad));
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
      });
      expect(sent).toEqual([null]);
      expect(screen.getByText('Waiting for a parent.')).toBeVisible();
      expect(screen.queryByText('This needs a parent.')).toBeNull();
      expect(screen.getByRole('button', { name: yesName })).toBeEnabled();
    },
  );

  it('lets a second answer go through with no pad once the first was signed in', async () => {
    let films = [201, 202].map((id) => ({
      ...filmDetail({
        id,
        title: `Film ${String(id)}`,
        state: 'waiting',
        askedBy: 3,
        canAnswer: true,
      }),
    }));
    const sent: (string | null)[] = [];
    let isSignedIn = false;
    renderModule(moviesModule, {
      at: '/movies',
      who: 'wall',
      api: {
        'GET /movies/films': ({ query }) => ({
          films: query.get('shelf') === 'waiting' ? films : [],
          kept: false,
        }),
        'POST /session/pin': () => {
          isSignedIn = true;
          return session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
        },
        'POST /movies/films/{id}/yes': ({ path, headers }) => {
          const pin = headers.get('X-Parent-Pin');
          sent.push(pin);
          if (!isSignedIn && pin === null) {
            return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
          }
          isSignedIn = true;
          const id = Number(path['id']);
          films = films.filter((film) => film.id !== id);
          return filmDetail({ id, state: 'coming', seerrStatus: 'approved' });
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Yes to Film 201' }));
    await tap(await screen.findByRole('dialog', { name: "Parent's PIN" }), '4821');
    await userEvent.click(await screen.findByRole('button', { name: 'Yes to Film 202' }));
    expect(await screen.findByText('Nobody is waiting.')).toBeVisible();
    expect(sent).toEqual([null, '4821', null]);
    expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
  });
});

describe('Yes, refused on its own words', () => {
  it('draws a 404 as sent and keeps the film waiting', async () => {
    lapsed('parent', () => refuse(404, 'That film is not here any more.'));
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    expect(await screen.findByText('That film is not here any more.')).toBeVisible();
    expect(screen.getByText('Waiting for a parent.')).toBeVisible();
    expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
  });

  it("leaves a 423 to the platform's pad, and says nothing after Cancel", async () => {
    const locked = "This screen is locked. It needs a parent's PIN.";
    lapsed('parent', () => refuse(423, locked));
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    const dialogs = await screen.findAllByRole('dialog');
    const pad = dialogs.at(-1);
    if (!pad) throw new Error('no pad opened');
    await within(pad).findByRole('button', { name: '4' });
    expect(screen.queryByText(locked)).toBeNull();
    await userEvent.click(cross(pad));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
    });
    expect(screen.queryByText(locked)).toBeNull();
    expect(screen.getByText('Waiting for a parent.')).toBeVisible();
  });
});

describe('the sentence under the buttons', () => {
  it('shows only the last answer sent: Yes refused, then Not this one refused differently', async () => {
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => waiting,
        'POST /movies/films/{id}/yes': () => refuse(409, 'Seerr is not connected.'),
        'POST /movies/films/{id}/no': () => refuse(502, 'The outside service did not answer.'),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    expect(await screen.findByText('Seerr is not connected.')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: noName }));
    expect(await screen.findByText('The outside service did not answer.')).toBeVisible();
    expect(screen.queryByText('Seerr is not connected.')).toBeNull();
  });

  it('clears when the next try works', async () => {
    let tries = 0;
    let film: FilmDetail = waiting;
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => film,
        'POST /movies/films/{id}/yes': () => {
          tries += 1;
          if (tries === 1) return refuse(502, 'The outside service did not answer.');
          film = coming;
          return film;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    expect(await screen.findByText('The outside service did not answer.')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: yesName }));
    expect(await screen.findByText('On its way.')).toBeVisible();
    expect(screen.queryByText('The outside service did not answer.')).toBeNull();
  });

  it('tells a screen reader an answer is being sent', async () => {
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => waiting,
        'POST /movies/films/{id}/yes': async () => {
          await new Promise((resolve) => setTimeout(resolve, 400));
          return coming;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    expect(await screen.findByRole('status')).toHaveTextContent('Sending.');
  });
});
