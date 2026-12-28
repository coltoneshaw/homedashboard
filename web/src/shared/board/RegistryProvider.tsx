import { use } from 'react';
import type { ReactNode } from 'react';
import { matchPath } from 'react-router';
import type { ConnectionState, Output, Module as Said } from '@/lib/wire';
import type { Module } from './module';
import { createRegistry, RegistryContext } from './registry';
import { ServerlessContext } from './serverless';
import { isConnectionOn, useConnectionsSaid } from './useConnections';
import { useOutputsSaid } from './useOutputs';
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
Every manifest path the server's answer took away: the routes of a page left
out or of a module switched off. Known, so an address that is one of them is
not found rather than drawn by an open route with a parameter.
*/
function closedPaths(manifest: readonly Module[], listed: readonly Module[]): readonly string[] {
  const open = new Set(
    listed.flatMap((module) => (module.routes ?? []).map((route) => route.path)),
  );
  return manifest.flatMap((module) =>
    (module.routes ?? []).map((route) => route.path).filter((path) => !open.has(path)),
  );
}

/**
Each module with only the widgets the server says this reader may see a tile
of (`widgets` on GET /modules), or none until it has said. The server is the
rule: a widget it leaves out is neither drawn, nor offered, nor read ahead.
*/
function seenOnly(modules: readonly Module[], seen: readonly string[] | undefined) {
  const kept = new Set(seen);
  return modules.map((module) => {
    if (!module.widgets) return module;
    const widgets = module.widgets.filter((widget) => kept.has(widget.id));
    return widgets.length === module.widgets.length ? module : { ...module, widgets };
  });
}

/**
A connection that is off but holds the seeded rows: its widgets keep showing them.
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
} {
  const waiting = new Map<string, readonly string[]>();
  const kept = modules.map((module) => {
    if (!module.widgets?.some((widget) => widget.needs.length > 0)) {
      return module;
    }
    const widgets = module.widgets.filter((widget) => {
      const named = widget.needs.map((key) => states.find((each) => each.key === key));
      const isOn = widget.needs.length === 0 || named.some((each) => isConnectionOn(each?.state));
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
  return { modules: kept, waiting };
}

/**
Leaves out the widgets that read an output this reader is not offered
(`needsOutputs`). Until the server has said which, or when it fails, every
widget stays: only a clear no leaves one out.
*/
function whileOffered(modules: readonly Module[], outputs: readonly Output[] | undefined) {
  if (outputs === undefined) return modules;
  const offered = new Set(outputs.map((output) => output.key));
  return modules.map((module) => {
    if (!module.widgets?.some((widget) => widget.needsOutputs.length > 0)) return module;
    const widgets = module.widgets.filter((widget) =>
      widget.needsOutputs.every((key) => offered.has(key)),
    );
    return { ...module, widgets };
  });
}

/**
Makes a list of modules the ones the shell is built from, as the server
says whoever is at this screen has them: less any a parent has switched
off, and less any page a parent keeps from this reader
(`docs/visibility.md`). Until the server has answered it is what it last
said to this screen, with no page in the dock when that was said to someone
else. If the list fails it is nothing, and the shell says so; only a screen
drawn with no server on purpose (`ServerlessContext`) has every module and
page. Its widgets are the ones the server sent this reader, and none until
it has answered.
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
  const isServerless = use(ServerlessContext);
  // A list that failed (a 500, no network) opens nothing: only a screen drawn
  // with no server on purpose has everything.
  const isFailed = said === undefined && !isServerless;
  let listed = modules;
  if (isFailed) listed = [];
  else if (said) listed = modules.flatMap((module) => asSaid(module, said.modules));
  // What was said to someone else, while this reader's answer is on its way:
  // the page on the screen stays, and the dock offers no page until the
  // server says which are theirs.
  const docked =
    said?.isTheirs === false
      ? listed.map(({ nav: _nav, talk: _talk, ...module }) => module)
      : listed;
  // With no server every widget is there; with one, only those it sent this reader.
  const isWidgetsKnown = said === undefined || said.widgets !== undefined;
  const outputs = useOutputsSaid(
    modules.some((module) => module.widgets?.some((widget) => widget.needsOutputs.length > 0)),
  );
  const on = whileOffered(said === undefined ? docked : seenOnly(docked, said.widgets), outputs);
  const { modules: shown, waiting } = connections
    ? whileConnected(on, connections)
    : { modules: on, waiting: undefined };
  const closed = closedPaths(modules, listed);
  return (
    <RegistryContext
      value={createRegistry(shown, {
        waiting,
        isWidgetsKnown,
        closed,
        isFailed,
        isPagesKnown: said?.isTheirs !== false,
      })}
    >
      {children}
    </RegistryContext>
  );
}
