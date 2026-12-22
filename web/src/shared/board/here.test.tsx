import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { useLocation } from 'react-router';
import { afterEach, describe, expect, it } from 'vitest';
import { Button, PageBar, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { person, session } from '@/test/wireFixtures';
import { BoardPage } from './BoardPage';
import { Screen } from './Screen';
import { useRaiseNotice } from './useNotices';
import { resetHere, useAskWho, useHere } from './index';

// The made-up family: Alex and Jo are parents with PINs, Finn and Wren are
// kids without.
const ALEX = 11;
const JO = 12;
const FINN = 13;
const WREN = 14;
const pins: Readonly<Record<string, number>> = { '1111': ALEX, '2222': JO };
const family = [
  person({ id: ALEX, name: 'Alex', initial: 'A', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
  person({ id: JO, name: 'Jo', initial: 'J', color: '#ffb3d4', role: 'parent', leftCount: 0 }),
  person({
    id: FINN,
    name: 'Finn',
    initial: 'F',
    color: '#9be7b8',
    role: 'kid',
    hasPin: false,
    leftCount: 0,
  }),
  person({
    id: WREN,
    name: 'Wren',
    initial: 'W',
    color: '#cbb8ff',
    role: 'kid',
    hasPin: false,
    leftCount: 0,
  }),
];

const roleOf = (id: number) => family.find((each) => each.id === id)?.role;

interface Wall {
  personId?: number | undefined;
  isLocked: boolean;
  deviceKind: 'wall' | 'browser';
}

/**
A server that keeps one session per screen the way the real one does: a PIN
opens only for who it names (or for whoever it belongs to when it names nobody), a face signs in a kid with no PIN on a wall
only, a new session ends the one before, and a locked screen takes a change
only from a parent.
*/
function wallServer(start: Partial<Wall> = {}) {
  const wall: Wall = { isLocked: false, deviceKind: 'wall', ...start };
  const log: string[] = [];
  const who = () => {
    const role = wall.personId === undefined ? undefined : roleOf(wall.personId);
    return session({
      isLocked: wall.isLocked,
      deviceKind: wall.deviceKind,
      ...(wall.personId !== undefined &&
        role !== undefined && {
          kind: 'pin',
          personId: wall.personId,
          role,
          canAdmin: role === 'parent',
        }),
    });
  };
  stubApi({
    'GET /session': () => who(),
    'GET /people': () => ({ people: family }),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => ({ modules: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': ({ path }) => ({
      key: path['key'] ?? '',
      isArranged: false,
      items: [],
      // The server's rule: a person arranges their own page, a parent any.
      canArrange:
        wall.personId !== undefined &&
        (roleOf(wall.personId) === 'parent' || path['key'] === `me.${String(wall.personId)}`),
    }),
    'POST /session/pin': ({ body }) => {
      log.push(
        body.personId === undefined
          ? `pin ${body.pin}`
          : `pin ${body.pin} for ${String(body.personId)}`,
      );
      const id = pins[body.pin];
      // A PIN that is not the named person's is a wrong guess, a parent's included.
      if (id === undefined || (body.personId !== undefined && id !== body.personId)) {
        return refuse(401, 'Wrong PIN. 4 tries left.');
      }
      if (body.parentOnly === true && roleOf(id) !== 'parent') {
        return refuse(403, "That is not a parent's PIN.");
      }
      wall.personId = id;
      return who();
    },
    'POST /session/face': ({ body }) => {
      log.push(`face ${String(body.personId)}`);
      if (wall.deviceKind !== 'wall') return refuse(409, 'On this screen you need a PIN.');
      wall.personId = body.personId;
      return who();
    },
    'DELETE /session/pin': () => {
      log.push('left');
      wall.personId = undefined;
      return new Response(null, { status: 204 });
    },
    'POST /notices': () => {
      if (wall.isLocked && roleOf(wall.personId ?? 0) !== 'parent') {
        log.push('refused');
        return refuse(423, "This screen is locked. It needs a parent's PIN.");
      }
      log.push('raised');
      return {
        id: 1,
        type: 'design.thing',
        module: 'design',
        subject: '',
        kind: 'event',
        level: 'attention',
        title: 'Watered',
        detail: '',
        count: 1,
        createdAt: '2026-12-14T08:00:00Z',
      };
    },
  });
  return { wall, log };
}

/**
A screen that says who a write would name, where it is, and has one thing
that needs a person and one change that goes to the server.
*/
function Probe({ personIds }: { personIds?: readonly number[] }) {
  const here = useHere();
  const { pathname } = useLocation();
  const who = useAskWho('water the plants', personIds ? { personIds } : {});
  const raise = useRaiseNotice();
  const [ran, setRan] = useState<readonly number[]>([]);
  return (
    <>
      <Text>{`For ${here.forId === undefined ? 'nobody' : String(here.forId)}`}</Text>
      <Text>{`At ${pathname}`}</Text>
      <Text>{`Ran for ${ran.length === 0 ? 'nobody' : ran.join(', ')}`}</Text>
      <Button
        onClick={() => {
          who.ask((id) => {
            setRan((before) => [...before, id]);
          });
        }}
      >
        Water the plants
      </Button>
      <Button
        onClick={() => {
          raise.mutate({
            type: 'design.thing',
            kind: 'event',
            level: 'attention',
            title: 'Watered',
          });
        }}
      >
        Say it was watered
      </Button>
      {who.dialog}
    </>
  );
}

function renderScreen(probe: { personIds?: readonly number[] } = {}) {
  renderUi(
    <Screen active="/today" header={<PageBar title="Today" />}>
      <Probe {...probe} />
    </Screen>,
    { route: '/today' },
  );
}

const dock = () => within(screen.getByRole('navigation', { name: 'Screens' }));

async function tap(name: string) {
  // The sample family has Alex too, so wait for the people the server sent.
  await dock().findByRole('button', { name: 'Finn' });
  await userEvent.click(await dock().findByRole('button', { name }));
}

async function typePin(pin: string, title?: string) {
  const pad = await screen.findByRole('dialog', title === undefined ? {} : { name: title });
  for (const digit of pin) {
    await userEvent.click(within(pad).getByRole('button', { name: digit }));
  }
}

afterEach(() => {
  resetHere();
});

describe('who is here', () => {
  it('signs a kid in by their face on the wall', async () => {
    const server = wallServer();
    renderScreen();
    await tap('Finn');
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    });
    expect(server.log).toEqual([`face ${String(FINN)}`]);
    expect(dock().getByRole('button', { name: 'Done' })).toBeVisible();
    expect(dock().getByRole('link', { name: 'My page' })).toHaveAttribute(
      'href',
      `/me/${String(FINN)}`,
    );
    // A face says who you are and goes nowhere.
    expect(screen.getByText('At /today')).toBeVisible();
    expect(screen.getByText(`For ${String(FINN)}`)).toBeVisible();
  });

  it('a pad opened from one face opens only for that person', async () => {
    const server = wallServer();
    renderScreen();
    await tap('Alex');
    const pad = await screen.findByRole('dialog', { name: "Alex's PIN" });
    expect(pad).toBeVisible();
    // Jo's PIN is right for Jo and wrong for this pad: nobody is signed in.
    await typePin('2222');
    expect(await within(pad).findByText('Wrong PIN. 4 tries left.')).toBeVisible();
    expect(server.log).toEqual([`pin 2222 for ${String(ALEX)}`]);
    expect(server.wall.personId).toBeUndefined();
    expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'false');
    expect(dock().getByRole('button', { name: 'Jo' })).toHaveAttribute('aria-pressed', 'false');
  });

  it('a pad opened from one face signs that person in with their own PIN', async () => {
    const server = wallServer();
    renderScreen();
    await tap('Alex');
    expect(await screen.findByRole('dialog', { name: "Alex's PIN" })).toBeVisible();
    await typePin('1111');
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    });
    expect(server.log).toEqual([`pin 1111 for ${String(ALEX)}`]);
  });

  it('lets a parent act for a kid without posting anything', async () => {
    const server = wallServer({ personId: ALEX });
    renderScreen();
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    });
    await tap('Finn');
    expect(await screen.findByText('Alex for Finn')).toBeInTheDocument();
    expect(screen.getByText(`For ${String(FINN)}`)).toBeVisible();
    expect(server.log).toEqual([]);
    // The session is still the parent's.
    expect(server.wall.personId).toBe(ALEX);
    expect(dock().getByRole('link', { name: 'My page' })).toHaveAttribute(
      'href',
      `/me/${String(FINN)}`,
    );
  });

  it('ends acting when the parent taps their own face', async () => {
    const server = wallServer({ personId: ALEX });
    renderScreen();
    await tap('Finn');
    expect(await screen.findByText('Alex for Finn')).toBeInTheDocument();
    await tap('Alex');
    expect(screen.queryByText('Alex for Finn')).not.toBeInTheDocument();
    expect(screen.getByText(`For ${String(ALEX)}`)).toBeVisible();
    expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    expect(server.log).toEqual([]);
  });

  it('asks the other parent for their PIN', async () => {
    const server = wallServer({ personId: ALEX });
    renderScreen();
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    });
    await tap('Jo');
    expect(await screen.findByRole('dialog', { name: "Jo's PIN" })).toBeVisible();
    expect(screen.getByText(`For ${String(ALEX)}`)).toBeVisible();
    expect(server.log).toEqual([]);
  });

  it('asks for a PIN for every face off the wall', async () => {
    const server = wallServer({ deviceKind: 'browser' });
    renderScreen();
    await tap('Finn');
    const pad = await screen.findByRole('dialog', { name: "Finn's PIN" });
    expect(
      within(pad).getByText(
        'Finn has no PIN. On this screen you need one. A parent can set it in Admin.',
      ),
    ).toBeVisible();
    expect(within(pad).queryByRole('button', { name: '1' })).not.toBeInTheDocument();
    expect(server.log).toEqual([]);
  });

  it('signs out on Done', async () => {
    const server = wallServer();
    renderScreen();
    await tap('Finn');
    await userEvent.click(await dock().findByRole('button', { name: 'Done' }));
    await waitFor(() => {
      expect(dock().queryByRole('button', { name: 'Done' })).not.toBeInTheDocument();
    });
    expect(server.log).toEqual([`face ${String(FINN)}`, 'left']);
    expect(screen.getByText('Tap your face')).toBeInTheDocument();
    expect(screen.getByText('For nobody')).toBeVisible();
  });

  it('puts the kid back after kid lock borrowed the screen', async () => {
    const server = wallServer({ isLocked: true });
    renderScreen();
    await tap('Finn');
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    });
    await userEvent.click(screen.getByRole('button', { name: 'Say it was watered' }));
    await typePin('1111', "A parent's PIN, to change this on a locked screen");
    await waitFor(() => {
      expect(server.log).toEqual([
        `face ${String(FINN)}`,
        'refused',
        'pin 1111',
        'raised',
        'left',
        `face ${String(FINN)}`,
      ]);
    });
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    });
  });

  it('does not put the kid back after a parent took the screen with the key', async () => {
    const server = wallServer();
    renderScreen();
    await tap('Finn');
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Finn' })).toHaveAttribute('aria-pressed', 'true');
    });
    await userEvent.click(screen.getByRole('button', { name: "A parent's PIN" }));
    await typePin('1111');
    await userEvent.click(
      await screen.findByRole('button', { name: 'A parent is signed in. Sign out' }),
    );
    await screen.findByRole('button', { name: "A parent's PIN" });
    await waitFor(() => {
      expect(screen.getByText('For nobody')).toBeVisible();
    });
    expect(server.log).toEqual([`face ${String(FINN)}`, 'pin 1111', 'left']);
  });

  it('treats a parent who came in by the key as here', async () => {
    wallServer();
    renderScreen();
    await userEvent.click(await screen.findByRole('button', { name: "A parent's PIN" }));
    await typePin('1111');
    await waitFor(() => {
      expect(dock().getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    });
    expect(dock().getByRole('button', { name: 'Done' })).toBeVisible();
    await tap('Finn');
    expect(await screen.findByText('Alex for Finn')).toBeInTheDocument();
  });

  it('shows a kid Arrange on their own page at the wall', async () => {
    wallServer();
    renderUi(<BoardPage board={`me.${String(FINN)}`} defaults={[]} title="Finn's day" />, {
      route: `/me/${String(FINN)}`,
    });
    await screen.findByRole('heading', { name: "Finn's day" });
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    await tap('Finn');
    // The shell decides nothing: signing in reads the board again, and the server says yes.
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeVisible();
  });
});

describe('useAskWho', () => {
  it('runs at once for whoever is here', async () => {
    const server = wallServer();
    renderScreen({ personIds: [FINN, WREN] });
    await tap('Finn');
    await screen.findByText(`For ${String(FINN)}`);
    await userEvent.click(screen.getByRole('button', { name: 'Water the plants' }));
    expect(screen.getByText(`Ran for ${String(FINN)}`)).toBeVisible();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(server.log).toEqual([`face ${String(FINN)}`]);
  });

  it('asks once when nobody is here, and runs for the face tapped', async () => {
    const server = wallServer();
    renderScreen({ personIds: [FINN, WREN] });
    await dock().findByRole('button', { name: 'Wren' });
    await userEvent.click(screen.getByRole('button', { name: 'Water the plants' }));
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    // The people who may, then the parents.
    expect(
      within(question)
        .getAllByRole('heading')
        .map((heading) => heading.textContent),
    ).toEqual(['Who is it?', 'Finn', 'Wren', 'Alex', 'Jo']);
    await userEvent.click(within(question).getByText('Wren'));
    expect(await screen.findByText(`Ran for ${String(WREN)}`)).toBeVisible();
    expect(server.log).toEqual([`face ${String(WREN)}`]);
    // The next tap asks nothing.
    await userEvent.click(screen.getByRole('button', { name: 'Water the plants' }));
    expect(screen.getByText(`Ran for ${String(WREN)}, ${String(WREN)}`)).toBeVisible();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('runs nothing when the question is dismissed', async () => {
    const server = wallServer();
    renderScreen({ personIds: [FINN, WREN] });
    await dock().findByRole('button', { name: 'Alex' });
    await userEvent.click(screen.getByRole('button', { name: 'Water the plants' }));
    await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    // And a pad opened from the question and dismissed runs nothing either.
    await userEvent.click(screen.getByRole('button', { name: 'Water the plants' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: 'Who is it?' })).getByText('Alex'),
    );
    await screen.findByRole('dialog', { name: "Alex's PIN" });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.getByText('Ran for nobody')).toBeVisible();
    expect(server.log).toEqual([]);
  });
});
