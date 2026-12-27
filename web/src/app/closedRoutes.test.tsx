import { screen } from '@testing-library/react';
import { matchPath } from 'react-router';
import { describe, expect, it, vi } from 'vitest';
import { RegistryProvider, useRegistry } from '@/shared/board';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, moduleEntry, moduleList, personList, session, themes } from '@/test/wireFixtures';
import { App } from './App';
import { modules } from './modules';

/**
Every page whose address an open route with a parameter of the same module
would also match: `/goals/year` beside `/goals/:personId?`.
*/
const swallowed = modules.flatMap((module) => {
  const routes = module.routes ?? [];
  return routes
    .filter((route) => !route.path.includes(':'))
    .filter((route) =>
      routes.some((other) => other.path.includes(':') && matchPath(other.path, route.path)),
    )
    .map((route) => ({
      module,
      path: route.path,
      param: routes.find((other) => other.path.includes(':'))?.path ?? '',
    }));
});

function Asks({ paths }: { paths: readonly string[] }) {
  const registry = useRegistry();
  return (
    <ul>
      {paths.map((path) => (
        <li key={path}>{`${path}: ${registry.isClosed(path) ? 'closed' : 'open'}`}</li>
      ))}
    </ul>
  );
}

describe('a page the server keeps from a reader', () => {
  it('has rows: the table is not empty', () => {
    expect(swallowed.map((row) => row.path)).toContain('/goals/year');
  });

  it.each(swallowed)(
    '$path closed is not found, though $param would match it',
    async ({ module, path, param }) => {
      const pages = (module.routes ?? [])
        .map((route) => route.path)
        .filter((each) => each !== path);
      stubApi({
        'GET /modules': () =>
          moduleList({
            modules: [
              moduleEntry({
                id: module.id,
                name: module.name,
                about: '',
                isEnabled: true,
                isCore: false,
                pages,
              }),
            ],
          }),
      });
      // The parameter route itself still opens for anything else.
      const other = param.replace(/:[a-zA-Z]+\??/, '3');
      renderUi(
        <RegistryProvider modules={modules}>
          <Asks paths={[path, other]} />
        </RegistryProvider>,
      );
      expect(await screen.findByText(`${path}: closed`)).toBeInTheDocument();
      expect(screen.getByText(`${other}: open`)).toBeInTheDocument();
    },
  );

  it('keeps nothing closed with no server', () => {
    stubApi({});
    renderUi(
      <RegistryProvider modules={modules}>
        <Asks paths={['/goals/year']} />
      </RegistryProvider>,
    );
    expect(screen.getByText('/goals/year: open')).toBeInTheDocument();
  });

  it.each(swallowed)(
    '$path closed draws Page not found in the app and reads nothing of its module',
    async ({ module, path }) => {
      const pages = (module.routes ?? [])
        .map((route) => route.path)
        .filter((each) => each !== path);
      stubApi({
        'GET /session': () => session(),
        'GET /people': () => personList(),
        'GET /themes': () => themes({ themes: [] }),
        'GET /notices': () => ({ notices: [] }),
        'GET /boards/{key}': () => board(),
        'GET /modules': () =>
          moduleList({
            modules: [
              moduleEntry({
                id: module.id,
                name: module.name,
                about: '',
                isEnabled: true,
                isCore: false,
                pages,
              }),
            ],
          }),
      });
      // Anything of the module's own the page would read is answered, and counted.
      const asked: string[] = [];
      const answer = fetch;
      vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
        const url = new URL(
          input instanceof Request ? input.url : String(input),
          'http://localhost',
        );
        if (url.pathname.startsWith(`/api/v1/${module.id}`)) {
          asked.push(url.pathname);
          return Promise.resolve(refuse(404, 'Not here.'));
        }
        return answer(input, init);
      });
      renderUi(<App />, { route: path });
      expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();
      expect(asked).toEqual([]);
    },
  );
});
