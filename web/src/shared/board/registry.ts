import { createContext, use } from 'react';
import { matchRoutes } from 'react-router';
import type { DockItem } from '@/shared/ds';
import type { AddAction } from './addAction';
import type { GoalOfferUi } from './goalOffer';
import type { GoalTemplate } from './goalTemplate';
import type { Module } from './module';
import type { Sheet } from './sheet';
import type { Widget } from './widget';

/**
Every module that is switched on, indexed the ways the shell asks.
*/
export interface Registry {
  modules: readonly Module[];
  nav: readonly DockItem[];
  widgets: readonly Widget[];
  sheets: readonly Sheet[];
  /**
  The sheet the dock's Talk to me opens: what the module that offers talk names, if one is on.
  */
  talk: string | undefined;
  /**
  Everything the dock's Add list may offer, from every module that is on,
  lowest rank first.
  */
  adds: readonly AddAction[];
  /**
  The sheet each notice type opens from the bell, by type, from every module's manifest.
  */
  noticeSheets: ReadonlyMap<string, string>;
  /**
  The notice types the bell lets a reader dismiss, from every module's manifest.
  */
  dismissibleNotices: ReadonlySet<string>;
  goalOffers: readonly GoalOfferUi[];
  goalTemplates: readonly GoalTemplate[];
  widget: (id: string) => Widget | undefined;
  /**
  The widgets left out because every connection they need is off, by id,
  with the name of what to connect. Their placements are kept in the layout.
  */
  waiting: ReadonlyMap<string, readonly string[]>;
  goalOffer: (type: string) => GoalOfferUi | undefined;
  /**
  False until the server has said which widgets this reader may see: the
  registry holds none meanwhile, and a board draws a placeholder for each
  tile rather than an empty board.
  */
  isWidgetsKnown: boolean;
  /**
  The manifest paths the server keeps from this reader (a page left out, or a
  switched-off module's). They are known but not open: an address whose best
  match is one of them is not found, even when an open route with a parameter
  would also match it (`/goals/year` closed is not `/goals/:personId?`).
  */
  closed: readonly string[];
  /**
  Whether an address is a page this reader was not given: its best match
  among every manifest route, ranked as the router ranks them, is closed.
  */
  isClosed: (pathname: string) => boolean;
  /**
  The server's list of modules failed: the registry holds nothing, and the
  shell says so with Try again.
  */
  isFailed: boolean;
  /**
  False while the server has not said which pages this reader may open and
  nothing was kept from the last time it said so: every page is listed
  meanwhile, so the shell mounts none after a change of reader.
  */
  isPagesKnown: boolean;
}

/**
Each module less the widgets that need a module that is not in the list,
so neither a board nor the gallery a parent adds from offers them. The
list is the modules that are on, so a widget comes back by itself when
what it needs is switched on again.
*/
function lessUnmet(modules: readonly Module[]): readonly Module[] {
  const on = new Set(modules.map((module) => module.id));
  return modules.map((module) => {
    const widgets = module.widgets?.filter((widget) =>
      widget.needsModules.every((id) => on.has(id)),
    );
    return widgets && widgets.length !== module.widgets?.length ? { ...module, widgets } : module;
  });
}

/**
Builds the registry from the list of modules that are on. An id used
twice is a mistake that would otherwise show the wrong tile, so it
throws. A widget that needs a module not in the list is left out
everywhere, and a board keeps its place (`needsModules`).
*/
export function createRegistry(
  all: readonly Module[],
  {
    waiting = new Map(),
    isWidgetsKnown = true,
    closed = [],
    isFailed = false,
    isPagesKnown = true,
  }: {
    waiting?: ReadonlyMap<string, readonly string[]> | undefined;
    isWidgetsKnown?: boolean;
    closed?: readonly string[];
    isFailed?: boolean;
    isPagesKnown?: boolean;
  } = {},
): Registry {
  const ids = new Set<string>();
  const everyWidget = all.flatMap((module) => module.widgets ?? []);
  for (const widget of everyWidget) {
    if (ids.has(widget.id)) throw new Error(`Two widgets are called "${widget.id}"`);
    ids.add(widget.id);
  }
  const modules = lessUnmet(all);
  const widgets = modules.flatMap((module) => module.widgets ?? []);
  const sheets = modules.flatMap((module) => module.sheets ?? []);
  const byId = new Map<string, Widget>(widgets.map((widget) => [widget.id, widget]));
  const sheetIds = new Set<string>();
  for (const sheet of sheets) {
    if (sheetIds.has(sheet.id)) throw new Error(`Two sheets are called "${sheet.id}"`);
    sheetIds.add(sheet.id);
  }
  const talking = modules.flatMap((module) => (module.talk === undefined ? [] : [module]));
  if (talking.length > 1) {
    throw new Error(`Two modules offer talk: ${talking.map((module) => module.id).join(', ')}`);
  }
  const talk = talking[0]?.talk;
  if (talk !== undefined && !talking[0]?.sheets?.some((sheet) => sheet.id === talk)) {
    throw new Error(`The talk sheet "${talk}" is not a sheet of its module`);
  }
  const adds = modules.flatMap((module) => module.adds ?? []).toSorted((a, b) => a.rank - b.rank);
  const actionIds = new Set<string>();
  for (const module of modules) {
    const offered = module.adds ?? [];
    for (const action of offered) {
      if (!action.id.startsWith(`${module.id}.`)) {
        throw new Error(`The add "${action.id}" is not one of "${module.id}"`);
      }
      if (actionIds.has(action.id)) throw new Error(`Two adds are called "${action.id}"`);
      actionIds.add(action.id);
      if (!module.sheets?.some((sheet) => sheet.id === action.sheet)) {
        throw new Error(
          `The add "${action.id}" opens "${action.sheet}", which is not a sheet of its module`,
        );
      }
    }
  }
  const noticeSheets = new Map<string, string>();
  for (const module of modules) {
    const own = Object.entries(module.noticeSheets ?? {});
    for (const [type, sheet] of own) {
      if (!type.startsWith(`${module.id}.`)) {
        throw new Error(`The notice "${type}" is not one of "${module.id}"`);
      }
      if (!module.sheets?.some((one) => one.id === sheet)) {
        throw new Error(
          `The notice "${type}" opens "${sheet}", which is not a sheet of its module`,
        );
      }
      noticeSheets.set(type, sheet);
    }
  }
  const dismissibleNotices = new Set<string>();
  for (const module of modules) {
    const types = module.dismissibleNotices ?? [];
    for (const type of types) {
      if (!type.startsWith(`${module.id}.`)) {
        throw new Error(`The notice "${type}" is not one of "${module.id}"`);
      }
      dismissibleNotices.add(type);
    }
  }
  const goalOffers = modules.flatMap((module) => module.goalOffers ?? []);
  const offerTypes = new Set<string>();
  for (const offer of goalOffers) {
    if (offerTypes.has(offer.type)) throw new Error(`Two goal offers are called "${offer.type}"`);
    offerTypes.add(offer.type);
  }
  const goalTemplates = modules.flatMap((module) => module.goalTemplates ?? []);
  const templateIds = new Set<string>();
  for (const template of goalTemplates) {
    if (templateIds.has(template.id)) {
      throw new Error(`Two goal templates are called "${template.id}"`);
    }
    templateIds.add(template.id);
  }
  const readyIds = new Set<string>();
  const readyTiles = modules.flatMap((module) => module.readyTiles ?? []);
  for (const tile of readyTiles) {
    if (readyIds.has(tile.id)) throw new Error(`Two ready tiles are called "${tile.id}"`);
    readyIds.add(tile.id);
  }
  const offerByType = new Map(goalOffers.map((offer) => [offer.type, offer]));
  return {
    modules,
    nav: modules.flatMap((module) => (module.nav ? [module.nav] : [])),
    widgets,
    sheets,
    talk,
    adds,
    noticeSheets,
    dismissibleNotices,
    goalOffers,
    goalTemplates,
    widget: (id) => byId.get(id),
    waiting,
    goalOffer: (type) => offerByType.get(type),
    isWidgetsKnown,
    closed,
    isFailed,
    isPagesKnown,
    isClosed: (pathname) => isClosedAt(modules, closed, pathname),
  };
}

/**
Whether the best match for an address, among the open routes and the closed
paths together, is a closed one: react-router ranks a literal segment above a
parameter, so a closed `/goals/year` wins over an open `/goals/:personId?`.
*/
function isClosedAt(
  modules: readonly Module[],
  closed: readonly string[],
  pathname: string,
): boolean {
  if (closed.length === 0) return false;
  const open = modules.flatMap((module) => (module.routes ?? []).map((route) => route.path));
  const routes = [...open, ...closed].map((path) => ({ path }));
  const best = matchRoutes(routes, pathname)?.at(-1)?.route.path;
  return best !== undefined && closed.includes(best);
}

export const RegistryContext = createContext<Registry>(createRegistry([]));

/**
The modules that are switched on.
*/
export function useRegistry(): Registry {
  return use(RegistryContext);
}
