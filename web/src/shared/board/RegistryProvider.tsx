import type { ReactNode } from 'react';
import { matchPath } from 'react-router';
import type { Module as Said } from '@/lib/wire';
import type { Module } from './module';
import { createRegistry, RegistryContext } from './registry';
import { useModulesSaid } from './useModuleSwitches';

/**
One module as the server says this reader has it: nothing when it is
switched off, and otherwise only the pages the server lists for them. A
page it leaves out has no route here, so its address is not a page, and a
module whose first page is left out has no place in the dock. The server
decides; this only draws its answer. A module the server does not name is
left as it is.
*/
function asSaid(module: Module, said: readonly Said[]): readonly Module[] {
  const entry = said.find((each) => each.id === module.id);
  if (!entry) return [module];
  if (!entry.isEnabled) return [];
  if (!module.routes) return [module];
  const routes = module.routes.filter((route) => entry.pages.includes(route.path));
  if (routes.length === module.routes.length) return [module];
  const { nav, ...rest } = module;
  const isReached = nav !== undefined && routes.some((route) => matchPath(route.path, nav.to));
  return [{ ...rest, routes, ...(isReached && { nav }) }];
}

/**
Makes a list of modules the ones the shell is built from, as the server
says whoever is at this screen has them: less any a parent has switched
off, and less any page a parent keeps from this reader
(`docs/visibility.md`). Until the server has answered it is what it last
said to this screen; with no server to ask, every module and page is there.
*/
export function RegistryProvider({
  modules,
  children,
}: {
  modules: readonly Module[];
  children: ReactNode;
}) {
  const said = useModulesSaid();
  const on = said ? modules.flatMap((module) => asSaid(module, said)) : modules;
  return <RegistryContext value={createRegistry(on)}>{children}</RegistryContext>;
}
