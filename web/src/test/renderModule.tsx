import type { QueryClient } from '@tanstack/react-query';
import { Route, Routes } from 'react-router';
import { IdleRoot, SheetHost } from '@/shared/board';
import type { Module } from '@/shared/board';
import { renderUi } from './renderUi';
import { refuse, stubApi } from './stubApi';
import type { Stubs } from './stubApi';
import { board, moduleList, personList, session } from './wireFixtures';

/**
Who is at the screen: a parent who has given their PIN, a kid signed in on
the wall, the wall as it is enrolled with nobody here, or a browser nobody
has enrolled.
*/
type Who = 'parent' | 'kid' | 'wall' | 'nobody';

// Who is signed in when the test does not say: the seed family's first
// parent, and its first kid.
const firstOf = { parent: 1, kid: 3 } as const;

function sessionOf(who: Who, personId?: number) {
  switch (who) {
    case 'parent':
    case 'kid': {
      const id = personId ?? firstOf[who];
      return () => session({ kind: 'pin', canAdmin: who === 'parent', personId: id, role: who });
    }
    case 'wall': {
      return () => session({ kind: 'device', canAdmin: false });
    }
    case 'nobody': {
      return () => refuse(401, 'This browser is not enrolled.');
    }
  }
}

/**
The test server's part of the rule for who arranges a board (`canArrange` in
`internal/httpapi/routes_boards.go`): a parent any board, a person their own
page `me.<id>`. A wall nobody is signed in at arranges nothing. It leaves out
what the server also refuses: a board a parent made, an inactive person and a
person a parent locked. A test of those answers `GET /boards/{key}` itself.
*/
function canArrangeBoard(who: Who, personId: number | undefined, key: string): boolean {
  if (who === 'parent') return true;
  if (who !== 'kid') return false;
  return key === `me.${String(personId ?? firstOf.kid)}`;
}

/**
The platform's side of the server, quiet: who is asking, the seed family,
the everyday theme, every module on, nothing wanting attention and no board
arranged yet. A test names only the routes its module adds or the ones it
wants to answer differently.
*/
function quietServer(who: Who, personId?: number): Stubs {
  return {
    'GET /session': sessionOf(who, personId),
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => moduleList(),
    'GET /notices': () => ({ notices: [] }),
    'GET /plus': () => ({ actions: [] }),
    'GET /boards/{key}': ({ path }) => {
      const key = path['key'] ?? '';
      return who === 'nobody'
        ? refuse(401, 'This browser is not enrolled.')
        : board({ key, canArrange: canArrangeBoard(who, personId, key) });
    },
  };
}

interface Mounted {
  /**
  The address to open: one of the module's own routes.
  */
  at: string;
  /**
  The module's own endpoints, and any of the platform's to answer
  differently, keyed and typed like `stubApi`.
  */
  api?: Stubs;
  /**
  Who is at the screen. Left out, a parent.
  */
  who?: Who;
  /**
  Which person is signed in, for a parent or a kid. Left out, the seed
  family's first of them.
  */
  personId?: number;
  /**
  Other modules to register beside it, when the page shows their widgets.
  */
  beside?: readonly Module[];
  /**
  The query client, for a test that holds answers before the page opens.
  */
  client?: QueryClient;
}

/**
Mounts one module the way the shell does: its manifest in the registry, its
routes in the router, the page at `at` on screen, over a quiet server. It is
the frontend twin of `moduletest.New(t)`: a module's test starts here, and
drives the page as a person would.

    renderModule(goalsModule, { at: '/goals/year' });
    expect(screen.getByRole('heading', { name: 'Our year' })).toBeVisible();
*/
export function renderModule(
  module: Module,
  { at, api = {}, who = 'parent', personId, beside = [], client }: Mounted,
) {
  stubApi({ ...quietServer(who, personId), ...api });
  const registered = [module, ...beside];
  return renderUi(
    <>
      <Routes>
        {registered.flatMap((each) =>
          (each.routes ?? []).map((route) => (
            <Route key={route.path} path={route.path} element={<route.Component />} />
          )),
        )}
        <Route path="*" element={<p>No page of this module is at this address.</p>} />
      </Routes>
      <IdleRoot />
    </>,
    { route: at, modules: registered, ...(client && { client }) },
  );
}

/**
Mounts one of a module's Admin sections, by its path in the manifest, as
Admin draws it: `renderAdmin(choresModule, 'rewards')`.
*/
export function renderAdmin(
  module: Module,
  section: string,
  { api = {}, who = 'parent', personId }: Pick<Mounted, 'api' | 'who' | 'personId'> = {},
) {
  const found = module.admin?.find((each) => each.path === section);
  if (!found) throw new Error(`${module.id} has no Admin section "${section}"`);
  stubApi({ ...quietServer(who, personId), ...api });
  return renderUi(
    <>
      <found.Component />
      <SheetHost />
    </>,
    {
      route: `/admin/${section}`,
      surface: 'admin',
      modules: [module],
    },
  );
}
