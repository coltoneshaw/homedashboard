import { createContext, use } from 'react';
import type { DockItem } from '@/shared/ds';
import type { MetricSource } from './metric';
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
  metrics: readonly MetricSource[];
  widget: (id: string) => Widget | undefined;
  /**
  The widgets left out because every connection they need is off, by id,
  with the name of what to connect. Their placements are kept in the layout.
  */
  waiting: ReadonlyMap<string, readonly string[]>;
  /**
  The widgets that draw seeded sample rows because their connection is off and
  holds nothing else, by id. A page that carries one says it is sample.
  */
  samples: ReadonlySet<string>;
}

/**
Builds the registry from the list of modules. An id used twice is a
mistake that would otherwise show the wrong tile, so it throws.
*/
export function createRegistry(
  modules: readonly Module[],
  waiting: ReadonlyMap<string, readonly string[]> = new Map(),
  samples: ReadonlySet<string> = new Set(),
): Registry {
  const widgets = modules.flatMap((module) => module.widgets ?? []);
  const sheets = modules.flatMap((module) => module.sheets ?? []);
  const byId = new Map<string, Widget>();
  for (const widget of widgets) {
    if (byId.has(widget.id)) throw new Error(`Two widgets are called "${widget.id}"`);
    byId.set(widget.id, widget);
  }
  const sheetIds = new Set<string>();
  for (const sheet of sheets) {
    if (sheetIds.has(sheet.id)) throw new Error(`Two sheets are called "${sheet.id}"`);
    sheetIds.add(sheet.id);
  }
  return {
    modules,
    nav: modules.flatMap((module) => (module.nav ? [module.nav] : [])),
    widgets,
    sheets,
    metrics: modules.flatMap((module) => (module.metrics ? [module.metrics] : [])),
    widget: (id) => byId.get(id),
    waiting,
    samples,
  };
}

export const RegistryContext = createContext<Registry>(createRegistry([]));

/**
The modules that are switched on.
*/
export function useRegistry(): Registry {
  return use(RegistryContext);
}
