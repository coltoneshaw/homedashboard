import { describe, expect, it } from 'vitest';
import { createRegistry, templateProblems, type Module } from '@/shared/board';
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
      'House',
      'Movies',
      'Money',
    ]);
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

  it("offers Money's budget on any board and has no tile for the parents alone", () => {
    const widgets = modules.find((module) => module.id === 'money')?.widgets ?? [];
    // The budget's tiles show what the server sends their reader, so nothing here holds them back.
    const open = widgets
      .filter((widget) => !widget.isParentsOnly && !widget.isPersonal)
      .map((widget) => widget.id);
    expect(open).toEqual([
      'money.used',
      'money.days',
      'money.budget',
      'money.spending',
      'money.went',
      'money.savings',
      'money.year',
    ]);
    expect(widgets.length).toBeGreaterThan(open.length);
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
  ])('names every $name after its module', ({ key }) => {
    for (const module of modules) {
      for (const name of key(module)) expect(name.startsWith(`${module.id}.`)).toBe(true);
    }
  });

  it('gives every template a type of its own module or a built-in, and puts on its board only widgets some module brings, at a size they allow', () => {
    expect(templateProblems(modules)).toEqual([]);
    expect(templateProblems([...modules, offerModule])).toEqual([]);
  });
});
