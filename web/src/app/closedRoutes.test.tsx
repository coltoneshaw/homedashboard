import { screen } from '@testing-library/react';
import { matchPath } from 'react-router';
import { describe, expect, it } from 'vitest';
import { RegistryProvider, useRegistry } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList } from '@/test/wireFixtures';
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
              {
                id: module.id,
                name: module.name,
                about: '',
                isEnabled: true,
                isCore: false,
                pages,
              },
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
});
