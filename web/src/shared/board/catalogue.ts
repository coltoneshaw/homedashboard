import type { Module } from './module';

/**
One module as plain data: everything it brings, by name and id.
*/
interface CatalogueEntry {
  id: string;
  name: string;
  /**
  Its dock entry's address, when it has a place in the dock.
  */
  dock?: string;
  pages: readonly string[];
  widgets: readonly {
    id: string;
    name: string;
    /**
    The shapes it can take, across by down. The first is the one it starts in.
    */
    sizes: readonly string[];
    /**
    True for a widget a board can hold many of, each with its own settings.
    */
    isRepeatable: boolean;
    hasChoices: boolean;
    /**
    What a parent can set on one tile: each field's key and what it asks.
    */
    settings: readonly { key: string; label: string; kind: string }[];
    /**
    Every key its settings keep, fields or not: what `parse` gives for
    nothing stored, since it returns each key with its default.
    */
    settingKeys: readonly string[];
    /**
    The kind of thing it shows, for a widget that only goes on a board for
    one thing of that kind.
    */
    subject?: string;
    /**
    True for a widget that only goes on one person's board.
    */
    isPersonal: boolean;
    /**
    True for a widget offered only on a board behind the parent PIN.
    */
    isParentsOnly: boolean;
    /**
    The other modules that must be on for it to be offered, for a widget that needs any.
    */
    needs?: readonly string[];
    /**
    The outputs it reads, for a widget that reads any.
    */
    needsOutputs?: readonly string[];
    /**
    The notice types whose count the tile carries.
    */
    notices: readonly string[];
    /**
    The ways a tile can be drawn, by id, the first being the one it starts
    in, for a widget with more than one.
    */
    looks?: readonly string[];
  }[];
  sheets: readonly string[];
  /**
  The sheet the dock's Talk to me opens, for the module that offers talk.
  */
  talk?: string;
  /**
  What it offers in the dock's Add list, and who may add each.
  */
  adds?: readonly { id: string; label: string; sheet: string; who: string; isOffAtFirst?: true }[];
  /**
  The kinds of goal it offers, by the key the server knows them by.
  */
  goalOffers: readonly { type: string }[];
  /**
  The ready-made goals it brings, and the widgets each one's board starts with.
  */
  goalTemplates: readonly {
    id: string;
    name: string;
    type: string;
    board: readonly { widget: string; size: string }[];
  }[];
  /**
  The tiles already filled in it offers: the widget each is and the output
  it follows.
  */
  readyTiles?: readonly {
    id: string;
    name: string;
    widget: string;
    size: string;
    follows: string;
  }[];
  admin: readonly { path: string; label: string }[];
  /**
  True when it tells the dock how much each person has left.
  */
  hasAttention: boolean;
}

/**
The whole dashboard as plain data: what each module puts on the wall. It is
kept in `docs/catalogue.json`, where a change to it shows in review, and
drawn on the design page.
*/
export function catalogueOf(modules: readonly Module[]): readonly CatalogueEntry[] {
  return modules.map((module) => ({
    id: module.id,
    name: module.name,
    ...(module.nav && { dock: module.nav.to }),
    pages: (module.routes ?? []).map((route) => route.path),
    widgets: (module.widgets ?? []).map((widget) => ({
      id: widget.id,
      name: widget.name,
      sizes: widget.sizes,
      isRepeatable: widget.isRepeatable,
      hasChoices: widget.hasChoices,
      settings: widget.fields,
      settingKeys: widget.settingKeys,
      ...(widget.subject !== undefined && { subject: widget.subject }),
      isPersonal: widget.isPersonal,
      isParentsOnly: widget.isParentsOnly,
      ...(widget.needsModules.length > 0 && { needs: widget.needsModules }),
      ...(widget.needsOutputs.length > 0 && { needsOutputs: widget.needsOutputs }),
      notices: widget.notices,
      ...(widget.looks.length > 0 && { looks: widget.looks.map((look) => look.id) }),
    })),
    sheets: (module.sheets ?? []).map((sheet) => sheet.id),
    ...(module.talk !== undefined && { talk: module.talk }),
    ...(module.adds && {
      adds: module.adds.map((action) => ({
        id: action.id,
        label: action.label,
        sheet: action.sheet,
        who: action.who,
        ...(action.isOffAtFirst === true && { isOffAtFirst: true as const }),
      })),
    }),
    goalOffers: (module.goalOffers ?? []).map((offer) => ({
      type: offer.type,
    })),
    goalTemplates: (module.goalTemplates ?? []).map((template) => ({
      id: template.id,
      name: template.name,
      type: template.type,
      board: template.board.map((tile) => ({
        widget: tile.widget,
        size: tile.size,
      })),
    })),
    ...(module.readyTiles &&
      module.readyTiles.length > 0 && {
        readyTiles: module.readyTiles.map((tile) => ({
          id: tile.id,
          name: tile.name,
          widget: tile.widget,
          size: tile.size,
          follows: tile.follows.ask.key,
        })),
      }),
    admin: (module.admin ?? []).map((section) => ({
      path: section.path,
      label: section.label,
    })),
    hasAttention: module.useAttention !== undefined,
  }));
}
