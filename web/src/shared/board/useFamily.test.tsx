import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Button, PageBar, Text } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { person, session } from '@/test/wireFixtures';
import type { PersonList } from '@/lib/wire';
import { Screen } from './Screen';
import { useFamily } from './useFamily';
import { useSay } from './useHere';

// The made-up family the drafted screens were drawn with. A real screen never draws them.
const SAMPLE_FACE = /\b(Alex|Jo|Fi|Wren)\b/;

// The household the server keeps: nobody shares a name with the made-up family.
const household = {
  people: [
    person({ id: 11, name: 'Morgan', color: '#9ec9ff', role: 'parent', leftCount: 0 }),
    person({ id: 12, name: 'Robin', color: '#9be7b8', role: 'kid', leftCount: 0 }),
  ],
};

/**
A wall a parent is signed in at. After the sign-out, `GET /people` answers as
`afterwards` says: never (still on its way) or with a failure.
*/
function wall(afterwards: 'held' | 'fails') {
  const state = { isParent: true, writes: [] as string[] };
  stubApi({
    'GET /session': () =>
      session(state.isParent ? { kind: 'pin', canAdmin: true, personId: 11, role: 'parent' } : {}),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => ({ modules: [], widgets: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /people': () => {
      if (state.isParent) return household;
      return afterwards === 'held'
        ? new Promise<PersonList>(() => undefined)
        : refuse(500, 'internal error');
    },
    'DELETE /session/pin': () => {
      state.isParent = false;
      return new Response(null, { status: 204 });
    },
    'POST /session/face': ({ body }) => {
      state.writes.push(`face ${String(body.personId)}`);
      return session();
    },
    'POST /session/pin': ({ body }) => {
      state.writes.push(`pin ${String(body.personId)}`);
      return refuse(401, 'Wrong PIN.');
    },
  });
  return state;
}

/**
What the family says, and a tap on the made-up family's Fi (id 3): nothing may be sent for it.
*/
function Family() {
  const family = useFamily();
  const say = useSay();
  return (
    <>
      <Text>{`${family.status}: ${String(family.people.length)} people`}</Text>
      <Button
        onClick={() => {
          say(3);
        }}
      >
        Tap Fi
      </Button>
    </>
  );
}

describe('the family before the server has named it', () => {
  it.each(['held', 'fails'] as const)(
    'draws no made-up face after a sign-out, when GET /people is %s',
    async (afterwards) => {
      wall(afterwards);
      renderUi(
        <Screen active="/today" header={<PageBar title="Today" />}>
          <Text>The page</Text>
        </Screen>,
        { route: '/today' },
      );
      // The household's own faces are drawn: the test can see a face.
      expect(await screen.findByLabelText('Robin')).toBeInTheDocument();
      expect(screen.queryAllByLabelText(SAMPLE_FACE)).toEqual([]);

      await userEvent.click(
        screen.getByRole('button', { name: 'A parent is signed in. Sign out' }),
      );
      await waitFor(() => {
        expect(screen.queryByLabelText('Robin')).toBeNull();
      });
      expect(screen.queryAllByLabelText(SAMPLE_FACE)).toEqual([]);
      expect(screen.queryAllByRole('button', { name: SAMPLE_FACE })).toEqual([]);
    },
  );

  it.each([
    { afterwards: 'held' as const, says: 'loading' },
    { afterwards: 'fails' as const, says: 'failed' },
  ])('says $says with nobody in it, and a tap sends no write', async ({ afterwards, says }) => {
    const state = wall(afterwards);
    state.isParent = false;
    renderUi(<Family />);
    expect(await screen.findByText(`${says}: 0 people`)).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Tap Fi' }));
    expect(state.writes).toEqual([]);
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});

describe('the family that cannot be read', () => {
  it('says so over the screen, and Try again asks the server again', async () => {
    let reads = 0;
    stubApi({
      'GET /session': () => session({ kind: 'device', canAdmin: false }),
      'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
      'GET /modules': () => ({ modules: [], widgets: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /people': () => {
        reads += 1;
        return reads === 1 ? refuse(500, 'internal error') : household;
      },
    });
    renderUi(
      <Screen active="/today" header={<PageBar title="Today" />}>
        <Text>The page</Text>
      </Screen>,
      { route: '/today' },
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the family');
    expect(screen.queryAllByLabelText(SAMPLE_FACE)).toEqual([]);
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByLabelText('Robin')).toBeInTheDocument();
    expect(screen.queryByText('Could not load the family')).toBeNull();
  });
});
