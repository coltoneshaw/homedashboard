import type { ReactNode } from 'react';
import { matchPath } from 'react-router';
import type { ConnectionState, Module as Said } from '@/lib/wire';
import type { Module } from './module';
import { createRegistry, RegistryContext } from './registry';
import { isConnectionOn, useConnectionsSaid } from './useConnections';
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
A connection that is off but holds the seeded rows: its widgets show them, marked as sample.
*/
function isSampleOnly(each: ConnectionState | undefined): boolean {
  return each?.sample === true && !isConnectionOn(each.state);
}

/**
Leaves out the widgets whose every connection is off or was never set up,
the way a module that is switched off is left out, and notes what each was
waiting for. A connection that is only planned is not named, as Admin cannot set it up yet. A connection the server does not name is off. A widget that
needs none is never touched.
*/
function whileConnected(
  modules: readonly Module[],
  states: readonly ConnectionState[],
): {
  modules: readonly Module[];
  waiting: Map<string, readonly string[]>;
  samples: Set<string>;
} {
  const waiting = new Map<string, readonly string[]>();
  const samples = new Set<string>();
  const kept = modules.map((module) => {
    if (!module.widgets?.some((widget) => widget.needs.length > 0 || widget.sampleOf.length > 0)) {
      return module;
    }
    const widgets = module.widgets.filter((widget) => {
      const named = widget.needs.map((key) => states.find((each) => each.key === key));
      const isSampled = [...widget.needs, ...widget.sampleOf].some((key) =>
        isSampleOnly(states.find((each) => each.key === key)),
      );
      const isOn = widget.needs.length === 0 || named.some((each) => isConnectionOn(each?.state));
      if (isSampled && (isOn || named.some((each) => isSampleOnly(each)))) samples.add(widget.id);
      if (isOn || named.some((each) => isSampleOnly(each))) return true;
      waiting.set(
        widget.id,
        widget.needs
          .filter((_, at) => named[at]?.state !== 'planned')
          .map((key) => states.find((each) => each.key === key)?.name ?? key),
      );
      return false;
    });
    return { ...module, widgets };
  });
  return { modules: kept, waiting, samples };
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
  const connections = useConnectionsSaid();
  const on = said ? modules.flatMap((module) => asSaid(module, said)) : modules;
  const {
    modules: shown,
    waiting,
    samples,
  } = connections
    ? whileConnected(on, connections)
    : { modules: on, waiting: undefined, samples: undefined };
  return (
    <RegistryContext value={createRegistry(shown, waiting, samples)}>{children}</RegistryContext>
  );
}
