import { describe, expect, it } from 'vitest';
import {
  createRegistry,
  offeredOn,
  readyTileProblems,
  templateProblems,
  type Module,
} from '@/shared/board';
import { offerModule } from '@/test/offerModule';
import { modules } from './modules';

describe('modules', () => {
  it('fills the dock from the modules that have a screen, in order', () => {
    expect(createRegistry(modules).nav.map((item) => item.label)).toEqual([
      'Today',
      'Calendar',
      'Chores',
      'Meals',
      'Goals',
      'Fitness',
      'House',
      'Movies',
      'Money',
      'People',
      'Admin',
    ]);
  });

  it('declares no page two deep', () => {
    // A page's Back goes to its parent, or to Today when the reader may not open
    // the parent: the client never learns a closed page's own parent. A page under
    // a page under another needs that walk first (Page.tsx, docs/modules.md).
    const routes = modules.flatMap((module) => module.routes ?? []);
    const deep = routes.filter((route) =>
      routes.some((above) => above.path === route.parent && above.parent !== undefined),
    );
    expect(deep.map((route) => route.path)).toEqual([]);
  });

  it('names every widget and sheet after the module that owns it', () => {
    for (const module of modules) {
      for (const each of [...(module.widgets ?? []), ...(module.sheets ?? [])]) {
        expect(each.id.startsWith(`${module.id}.`)).toBe(true);
      }
    }
  });

  it('gives every widget a first size it can start with', () => {
    for (const widget of createRegistry(modules).widgets) {
      expect(widget.sizes.length).toBeGreaterThan(0);
    }
  });

  // The server holds every board item's widget to this shape (wire.BoardItem
  // and the board_items CHECK): a widget id outside it can never be saved.
  it.each(
    modules.flatMap((module) => (module.widgets ?? []).map((widget) => [module.id, widget.id])),
  )('%s: the widget %s fits a board item', (_module, id) => {
    expect(id).toMatch(/^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$/);
  });

  it("offers a kid's page only the kid's Money tiles, and the parents' Money board the family's", () => {
    const widgets = modules.find((module) => module.id === 'money')?.widgets ?? [];
    const family = [
      'money.used',
      'money.days',
      'money.budget',
      'money.spending',
      'money.went',
      'money.accounts',
      'money.savings',
      'money.flow',
      'money.waiting',
      'money.checkin',
      'money.coming',
      'money.year',
      'money.linked',
    ];
    const subject = { kind: 'person', id: '3' };
    const onKidPage = widgets.filter(offeredOn({ subject })).map((widget) => widget.id);
    expect(onKidPage.length).toBeGreaterThan(0);
    expect(onKidPage.every((id) => id.startsWith('money.kid'))).toBe(true);
    const onMoneyBoard = widgets
      .filter(offeredOn({ isParentsBoard: true }))
      .map((widget) => widget.id);
    expect(onMoneyBoard).toEqual(expect.arrayContaining(family));
    expect(widgets.filter((widget) => widget.isParentsOnly).map((widget) => widget.id)).toEqual(
      family,
    );
  });

  it('gives every widget a parent fills in fields to fill and a picture for the gallery', () => {
    const fillIn = createRegistry(modules).widgets.filter((widget) => widget.isRepeatable);
    expect(fillIn.length).toBeGreaterThan(0);
    for (const widget of fillIn) {
      expect(widget.fields.length, widget.id).toBeGreaterThan(0);
      expect(widget.preview, widget.id).toBeDefined();
    }
  });

  it('keeps each setting of a widget under a name of its own', () => {
    for (const widget of createRegistry(modules).widgets) {
      const keys = widget.fields.map((field) => field.key);
      expect(new Set(keys).size, widget.id).toBe(keys.length);
    }
  });

  it('no widget needs a module that does not exist', () => {
    const ids = new Set(modules.map((module) => module.id));
    for (const module of modules) {
      const widgets = module.widgets ?? [];
      for (const widget of widgets) {
        for (const needed of widget.needsModules) {
          // Its own module being on is already what lets it be drawn at all.
          expect(needed, widget.id).not.toBe(module.id);
          expect(ids.has(needed), `${widget.id} needs ${needed}`).toBe(true);
        }
      }
    }
  });

  it.each([
    {
      name: 'goal offer',
      key: (module: Module) => (module.goalOffers ?? []).map((each) => each.type),
    },
    {
      name: 'goal template',
      key: (module: Module) => (module.goalTemplates ?? []).map((each) => each.id),
    },
    {
      name: 'ready tile',
      key: (module: Module) => (module.readyTiles ?? []).map((each) => each.id),
    },
  ])('names every $name after its module', ({ key }) => {
    for (const module of modules) {
      for (const name of key(module)) expect(name.startsWith(`${module.id}.`)).toBe(true);
    }
  });

  it('gives every template a type of its own module or a built-in, and puts on its board only widgets some module brings, at a size they allow', () => {
    expect(templateProblems(modules)).toEqual([]);
    expect(templateProblems([...modules, offerModule])).toEqual([]);
  });

  it('makes every ready tile of a widget some module brings, with a follow field for its number', () => {
    expect(readyTileProblems(modules)).toEqual([]);
  });
});
