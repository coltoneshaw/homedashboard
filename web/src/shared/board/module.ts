import type { ComponentType } from 'react';
import type { DockAdd, DockItem } from '@/shared/ds';
import type { AddAction } from './addAction';
import type { GoalOfferUi } from './goalOffer';
import type { GoalTemplate } from './goalTemplate';
import type { ReadyTile } from './readyTile';
import type { Sheet } from './sheet';
import type { Placement, Widget } from './widget';

/**
One page a module answers.
*/
export interface ModuleRoute {
  path: string;
  Component: ComponentType;
  /**
  What the page is called, at its top and in the trail of the pages under
  it. Left out, the module's name.
  */
  title?: string;
  /**
  The address of the page this one is reached from: "/goals" for
  "/goals/year". It is where back goes and what comes before this page in
  the trail. Left out for a module's first page.
  */
  parent?: string;
  /**
  The board the page is, when it is one: its key and the tiles it starts
  with, the same two the page gives `BoardPage`. The platform fetches what
  its tiles read before the page is opened (`warm.ts`).
  */
  board?: { key: string; defaults: readonly Placement[] };
}

/**
One section of Admin a module brings: the forms for what it keeps.
*/
export interface AdminSection {
  /**
  Its address under /admin: "chores".
  */
  path: string;
  label: string;
  /**
  Which fold of the Admin menu it sits in. The names and their order are the
  platform's; a section only picks one.
  */
  group: 'family' | 'everyday' | 'goals' | 'wall' | 'system';
  /**
  One line on the Admin overview saying what is set up there.
  */
  about: string;
  Component: ComponentType;
}

/**
Everything one area of the dashboard brings: its place in the dock, its
pages, the widgets it can put on a board and the sheets it can open. The
shell is built from the list of these and knows nothing else about a module.
*/
export interface Module {
  id: string;
  name: string;
  /**
  Its place in the dock. Leave out for a module with no screen of its own.
  */
  nav?: DockItem;
  routes?: readonly ModuleRoute[];
  widgets?: readonly Widget[];
  sheets?: readonly Sheet[];
  /**
  The id of its own sheet that the dock's Talk to me opens. Only one module
  offers it; the dock draws Talk to me only while a module on offers it.
  */
  talk?: string;
  /**
  What it offers in the dock's Add list, each opening one of its own sheets.
  */
  adds?: readonly AddAction[];
  /**
  What it offers first in the dock's Add list that acts in one tap, with no
  sheet: a goal's own button. Only what this reader may do.
  */
  usePlusTaps?: () => readonly DockAdd[];
  /**
  Its sections in Admin.
  */
  admin?: readonly AdminSection[];
  /**
  The screen half of the things it offers as goals.
  */
  goalOffers?: readonly GoalOfferUi[];
  /**
  Ready-made goals it brings.
  */
  goalTemplates?: readonly GoalTemplate[];
  /**
  Tiles already filled in that it offers in the gallery.
  */
  readyTiles?: readonly ReadyTile[];
  /**
  How many things each person still has to do because of this module, by
  person id. The shell adds every module's together for the faces in the dock.
  */
  useAttention?: () => Readonly<Record<number, number>>;
  /**
  Where a tap on one of its notices in the bell leads: the notice type to the id of one of its
  own sheets ("money.waiting" to "money.waiting"). A type left out opens nothing.
  */
  noticeSheets?: Readonly<Record<string, string>>;
  /**
  The notice types a reader may dismiss from the bell although they stand until dealt with. The
  bell shows "Dismiss" on their row.
  */
  dismissibleNotices?: readonly string[];
}

/**
Declares a module. The shape is checked here so a manifest reads as plain data.
*/
export function defineModule(module: Module): Module {
  return module;
}
