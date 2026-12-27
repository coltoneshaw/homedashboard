import { IconPlus, IconRun } from '@tabler/icons-react';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { moduleEntry, moduleList } from '@/test/wireFixtures';
import { renderUi, stubApi } from '@/test/renderUi';
import { defineGoalOffer } from './goalOffer';
import { defineGoalTemplate, templateProblems } from './goalTemplate';
import type { TemplateTile } from './goalTemplate';
import { defineModule } from './module';
import type { AddAction } from './addAction';
import { RegistryProvider } from './RegistryProvider';
import { createRegistry, useRegistry } from './registry';
import { defineSheet } from './sheet';
import { defineWidget, noSettings } from './widget';

const clock = () =>
  defineWidget({
    id: 'a.clock',
    name: 'Clock',
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => null,
  });

const both = () =>
  defineWidget({
    id: 'a.both',
    name: 'Both',
    sizes: ['1x1'],
    needsModules: ['b'],
    parse: noSettings,
    Component: () => null,
  });
const ids = (widgets: readonly { id: string }[] | undefined) => widgets?.map((each) => each.id);

describe('createRegistry', () => {
  it('refuses two widgets with one id', () => {
    const twice = defineModule({
      id: 'a',
      name: 'A',
      widgets: [clock(), clock()],
    });
    expect(() => createRegistry([twice])).toThrow('Two widgets are called "a.clock"');
  });

  it('finds a widget by id, and nothing for one no module brings', () => {
    const registry = createRegistry([defineModule({ id: 'a', name: 'A', widgets: [clock()] })]);
    expect(registry.widget('a.clock')?.name).toBe('Clock');
    expect(registry.widget('b.gone')).toBeUndefined();
  });

  it('leaves out a widget whose needed module is off', () => {
    // The list the registry is given is the modules that are on, so B being absent is B off.
    const registry = createRegistry([
      defineModule({ id: 'a', name: 'A', widgets: [clock(), both()] }),
    ]);
    expect(registry.widget('a.both')).toBeUndefined();
    expect(ids(registry.widgets)).toEqual(['a.clock']);
    expect(ids(registry.modules[0]?.widgets)).toEqual(['a.clock']);
  });

  it('brings it back when the needed module is on', () => {
    const registry = createRegistry([
      defineModule({ id: 'a', name: 'A', widgets: [clock(), both()] }),
      defineModule({ id: 'b', name: 'B' }),
    ]);
    expect(registry.widget('a.both')?.name).toBe('Both');
    expect(ids(registry.widgets)).toEqual(['a.clock', 'a.both']);
    expect(ids(registry.modules[0]?.widgets)).toEqual(['a.clock', 'a.both']);
  });
});

const offer = (type: string) => defineGoalOffer({ type, icon: IconRun });
const template = (
  id: string,
  type = 'a.miles',
  board: readonly TemplateTile[] = [{ widget: 'a.clock', size: '1x1' }],
) => defineGoalTemplate({ id, name: id, blurb: '', type, form: {}, board });

describe('goal offers and templates', () => {
  it("flattens every module's goal offers and templates", () => {
    const registry = createRegistry([
      defineModule({
        id: 'a',
        name: 'A',
        goalOffers: [offer('a.miles')],
        goalTemplates: [template('a.run')],
      }),
      defineModule({ id: 'b', name: 'B', goalOffers: [offer('b.pages')] }),
    ]);
    expect(registry.goalOffers.map((each) => each.type)).toEqual(['a.miles', 'b.pages']);
    expect(registry.goalTemplates.map((each) => each.id)).toEqual(['a.run']);
    expect(registry.goalOffer('b.pages')?.type).toBe('b.pages');
    expect(registry.goalOffer('a.gone')).toBeUndefined();
  });

  it.each([
    {
      name: 'goal offers for one type',
      modules: [
        defineModule({ id: 'a', name: 'A', goalOffers: [offer('a.miles')] }),
        defineModule({ id: 'b', name: 'B', goalOffers: [offer('a.miles')] }),
      ],
      message: 'Two goal offers are called "a.miles"',
    },
    {
      name: 'templates with one id',
      modules: [
        defineModule({
          id: 'a',
          name: 'A',
          goalTemplates: [template('a.run'), template('a.run')],
        }),
      ],
      message: 'Two goal templates are called "a.run"',
    },
  ])('refuses two $name', ({ modules, message }) => {
    expect(() => createRegistry(modules)).toThrow(message);
  });

  it('says what is wrong with a template', () => {
    const problems = templateProblems([
      defineModule({
        id: 'a',
        name: 'A',
        widgets: [clock()],
        goalOffers: [offer('b.miles')],
        goalTemplates: [
          template('a.fine', 'a.miles'),
          template('a.built-in', 'count'),
          template('c.stray'),
          template('a.foreign', 'b.miles'),
          template('a.nobody', 'a.miles', [{ widget: 'z.gone', size: '1x1' }]),
          template('a.big', 'a.miles', [{ widget: 'a.clock', size: '2x2' }]),
        ],
      }),
    ]);
    expect(problems).toHaveLength(5);
    expect(problems.join('\n')).toContain('"b.miles" is not named after its module "a"');
    expect(problems.join('\n')).toContain('"c.stray" is not named after its module "a"');
    expect(problems.join('\n')).toContain('"a.foreign" makes "b.miles"');
    expect(problems.join('\n')).toContain('"z.gone", which no module brings');
    expect(problems.join('\n')).toContain('"a.clock" at 2x2');
  });
});

const said = (isEnabled: boolean, pages: string[]) =>
  moduleList({
    modules: [moduleEntry({ id: 'a', name: 'A', about: '', isEnabled, isCore: false, pages })],
  });

function Counts() {
  const registry = useRegistry();
  return (
    <p>
      {registry.goalOffers.length} offers, {registry.goalTemplates.length} templates
    </p>
  );
}

describe("the registry under the server's say", () => {
  const manifest = defineModule({
    id: 'a',
    name: 'A',
    routes: [
      { path: '/a', Component: () => null },
      { path: '/a/secret', Component: () => null },
    ],
    goalOffers: [offer('a.miles')],
    goalTemplates: [template('a.run')],
  });

  it("drops a switched-off module's offers and templates", async () => {
    stubApi({ 'GET /modules': () => said(false, []) });
    renderUi(
      <RegistryProvider modules={[manifest]}>
        <Counts />
      </RegistryProvider>,
    );
    expect(await screen.findByText('0 offers, 0 templates')).toBeInTheDocument();
  });

  it('keeps the offers of a module whose page is left out', async () => {
    stubApi({ 'GET /modules': () => said(true, ['/a']) });
    renderUi(
      <RegistryProvider modules={[manifest]}>
        <Counts />
      </RegistryProvider>,
    );
    expect(await screen.findByText('1 offers, 1 templates')).toBeInTheDocument();
  });
});

function Widgets() {
  const registry = useRegistry();
  const names = registry.widgets.map((widget) => widget.id).join(', ');
  return <p>{registry.isWidgetsKnown ? `Widgets: ${names || 'none'}` : 'Widgets not known'}</p>;
}

const money = () =>
  defineWidget({
    id: 'a.money',
    name: 'Money',
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => null,
  });

describe('the widgets the server sends a reader', () => {
  const manifest = defineModule({ id: 'a', name: 'A', widgets: [clock(), money()] });
  const listed = [{ id: 'a', name: 'A', about: '', isEnabled: true, isCore: false, pages: [] }];

  it.each([
    { name: 'only those it sends', widgets: ['a.clock'], says: 'Widgets: a.clock' },
    {
      name: 'every one it sends',
      widgets: ['a.clock', 'a.money'],
      says: 'Widgets: a.clock, a.money',
    },
    { name: 'none when it sends none', widgets: [], says: 'Widgets: none' },
  ])('holds $name', async ({ widgets, says }) => {
    stubApi({ 'GET /modules': () => moduleList({ modules: listed, widgets }) });
    renderUi(
      <RegistryProvider modules={[manifest]}>
        <Widgets />
      </RegistryProvider>,
    );
    expect(await screen.findByText(says)).toBeInTheDocument();
  });

  it('holds none, and says so, until the server answers', () => {
    stubApi({ 'GET /modules': () => new Promise<never>(() => undefined) });
    renderUi(
      <RegistryProvider modules={[manifest]}>
        <Widgets />
      </RegistryProvider>,
    );
    expect(screen.getByText('Widgets not known')).toBeInTheDocument();
  });
});

describe('the module that offers talk', () => {
  const talker = (id: string, talk?: string) =>
    defineModule({
      id,
      name: id,
      sheets: [defineSheet({ id: `${id}.talk`, Component: () => null })],
      ...(talk !== undefined && { talk }),
    });

  it.each([
    { name: 'none offers it', all: [talker('a'), talker('b')], talk: undefined },
    { name: 'one offers it', all: [talker('a'), talker('b', 'b.talk')], talk: 'b.talk' },
  ])('names its sheet when $name', ({ all, talk }) => {
    expect(createRegistry(all).talk).toBe(talk);
  });

  it.each([
    {
      name: 'two offer it',
      all: [talker('a', 'a.talk'), talker('b', 'b.talk')],
      says: 'Two modules offer talk: a, b',
    },
    {
      name: 'its sheet is not its own',
      all: [talker('a', 'nobody.talk')],
      says: 'The talk sheet "nobody.talk" is not a sheet of its module',
    },
    {
      name: "its sheet is another module's",
      all: [talker('a', 'b.talk'), talker('b')],
      says: 'The talk sheet "b.talk" is not a sheet of its module',
    },
  ])('refuses when $name', ({ all, says }) => {
    expect(() => createRegistry(all)).toThrow(says);
  });
});

const adder = (id: string, adds: readonly Omit<AddAction, 'icon' | 'who'>[]) =>
  defineModule({
    id,
    name: id,
    sheets: [defineSheet({ id: `${id}.add`, Component: () => null })],
    adds: adds.map((each) => ({ ...each, icon: IconPlus, who: 'anyone' })),
  });

describe("the dock's Add list", () => {
  it("gathers every module's adds, lowest rank first", () => {
    const registry = createRegistry([
      adder('a', [{ id: 'a.late', label: 'Late', sheet: 'a.add', rank: 30 }]),
      adder('b', [
        { id: 'b.first', label: 'First', sheet: 'b.add', rank: 10 },
        { id: 'b.middle', label: 'Middle', sheet: 'b.add', rank: 20 },
      ]),
      adder('c', []),
    ]);
    expect(ids(registry.adds)).toEqual(['b.first', 'b.middle', 'a.late']);
  });

  it.each([
    {
      name: "its id is not its module's",
      all: [adder('a', [{ id: 'b.thing', label: 'Thing', sheet: 'a.add', rank: 1 }])],
      says: 'The add "b.thing" is not one of "a"',
    },
    {
      name: 'two have one id',
      all: [
        adder('a', [
          { id: 'a.thing', label: 'Thing', sheet: 'a.add', rank: 1 },
          { id: 'a.thing', label: 'Again', sheet: 'a.add', rank: 2 },
        ]),
      ],
      says: 'Two adds are called "a.thing"',
    },
    {
      name: "its sheet is another module's",
      all: [
        adder('a', [{ id: 'a.thing', label: 'Thing', sheet: 'b.add', rank: 1 }]),
        adder('b', []),
      ],
      says: 'The add "a.thing" opens "b.add", which is not a sheet of its module',
    },
  ])('refuses when $name', ({ all, says }) => {
    expect(() => createRegistry(all)).toThrow(says);
  });
});
