import { Route, Routes } from 'react-router';
import type { Module } from '@/shared/board';
import { renderUi } from './renderUi';
import { refuse, stubApi } from './stubApi';
import type { Stubs } from './stubApi';
import { personList, session } from './wireFixtures';

/**
Who is at the screen: a parent who has given their PIN, the wall as it is
enrolled, or a browser nobody has enrolled.
*/
type Who = 'parent' | 'wall' | 'nobody';

const sessions = {
  parent: () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
  wall: () => session({ kind: 'device', canAdmin: false }),
  nobody: () => refuse(401, 'This browser is not enrolled.'),
};

/**
The platform's side of the server, quiet: who is asking, the seed family,
the everyday theme, every module on, nothing wanting attention and no board
arranged yet. A test names only the routes its module adds or the ones it
wants to answer differently.
*/
function quietServer(who: Who): Stubs {
  return {
    'GET /session': sessions[who],
    'GET /people': () => personList(),
    'GET /themes': () => ({ active: 'everyday', shown: '', themes: [] }),
    'GET /modules': () => ({ modules: [] }),
    'GET /notices': () => ({ notices: [] }),
    'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.'),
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
  who?: Who;
  /**
  Other modules to register beside it, when the page shows their widgets.
  */
  beside?: readonly Module[];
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
  { at, api = {}, who = 'parent', beside = [] }: Mounted,
) {
  stubApi({ ...quietServer(who), ...api });
  const registered = [module, ...beside];
  return renderUi(
    <Routes>
      {registered.flatMap((each) =>
        (each.routes ?? []).map((route) => (
          <Route key={route.path} path={route.path} element={<route.Component />} />
        )),
      )}
      <Route path="*" element={<p>No page of this module is at this address.</p>} />
    </Routes>,
    { route: at, modules: registered },
  );
}

/**
Mounts one of a module's Admin sections, by its path in the manifest, as
Admin draws it: `renderAdmin(choresModule, 'rewards')`.
*/
export function renderAdmin(
  module: Module,
  section: string,
  { api = {}, who = 'parent' }: Pick<Mounted, 'api' | 'who'> = {},
) {
  const found = module.admin?.find((each) => each.path === section);
  if (!found) throw new Error(`${module.id} has no Admin section "${section}"`);
  stubApi({ ...quietServer(who), ...api });
  return renderUi(<found.Component />, {
    route: `/admin/${section}`,
    surface: 'admin',
    modules: [module],
  });
}
