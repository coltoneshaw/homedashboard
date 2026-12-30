import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement } from 'react';
import { describe, expect, it, vi } from 'vitest';
import type { Output, OutputAsk } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goalChoice,
  goalUnit,
  listSummary,
  offeredOutput,
  outputAsk,
  outputField,
  personList,
} from '@/test/wireFixtures';
import { fieldSettings } from './fieldSettings';
import { defineModule } from './module';

const { parse } = fieldSettings({
  defaults: { title: 'Note', count: 3, look: 'plain', isOn: false },
  fields: [
    { kind: 'text', key: 'title', label: 'Title' },
    { kind: 'number', key: 'count', label: 'How many', min: 1, max: 5 },
    { kind: 'select', key: 'look', label: 'Look', options: ['plain', 'loud'] },
    { kind: 'switch', key: 'isOn', label: 'On' },
  ],
});

// A server that never answers, for what the panel does before GET /outputs lands.
const never = new Promise<{ outputs: Output[] }>(() => undefined);

const output = (overrides: Partial<Output>): Output =>
  offeredOutput({
    key: 'fitness.miles',
    module: 'fitness',
    label: 'Miles run',
    blurb: '',
    kind: 'number',
    for: ['people'],
    isParentsOnly: false,
    fields: [],
    unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 }),
    shape: 'total',
    windows: ['today', 'week', 'month', 'year'],
    isByDay: true,
    ...overrides,
  });

// A share of each budget category, picked by category, and one with nothing to pick.
const percent = { kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 } as const;
const shares = [
  output({
    key: 'money.share',
    module: 'money',
    label: 'Share',
    for: ['household'],
    unit: percent,
    shape: 'level',
    windows: [],
    isByDay: false,
    fields: [
      outputField({
        key: 'category',
        label: 'Category',
        help: '',
        kind: 'one',
        isRequired: true,
        choices: [
          goalChoice({ value: '7', label: 'Groceries', group: '', tag: 'limit' }),
          goalChoice({ value: '9', label: 'Camp fund', group: '', tag: 'pot' }),
        ],
      }),
    ],
  }),
  output({
    key: 'money.flow',
    module: 'money',
    label: 'Money out against money in',
    for: ['household'],
    unit: percent,
    shape: 'level',
    windows: [],
    isByDay: false,
  }),
  output({ for: ['household'] }),
];
const moneyAndFitness = [
  defineModule({ id: 'money', name: 'Money' }),
  defineModule({ id: 'fitness', name: 'Fitness' }),
];

function optionsOf(select: HTMLElement): (string | null)[] {
  return within(select)
    .getAllByRole('option')
    .map((option) => option.textContent);
}

// A tile that shows one of the household's lists.
const listTile = fieldSettings<{ listId: number }>({
  defaults: { listId: 0 },
  fields: [{ kind: 'list', key: 'listId', label: 'List' }],
});

describe('fieldSettings', () => {
  it.each([
    { raw: { listId: 4 }, listId: 4 },
    { raw: { listId: 0 }, listId: 0 },
    { raw: { listId: -2 }, listId: 0 },
    { raw: { listId: 1.5 }, listId: 0 },
    { raw: { listId: '4' }, listId: 0 },
    { raw: null, listId: 0 },
  ])('reads $raw as list $listId', ({ raw, listId }) => {
    expect(listTile.parse(raw)).toEqual({ listId });
  });

  it('offers the lists the server sends and keeps the one picked by its id', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /lists': () => ({
        lists: [listSummary({ id: 3, name: 'Packing' }), listSummary({ id: 5, name: 'Hardware' })],
      }),
    });
    const onChange = vi.fn();
    const { unmount } = renderUi(
      createElement(listTile.Settings, { settings: { listId: 0 }, onChange }),
    );
    const list = await screen.findByRole('combobox', { name: 'List' });
    await within(list).findByRole('option', { name: 'Hardware' });
    expect(optionsOf(list)).toEqual(expect.arrayContaining(['Packing', 'Hardware']));
    await userEvent.selectOptions(list, 'Hardware');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ listId: 5 });
    unmount();
    renderUi(createElement(listTile.Settings, { settings: { listId: 3 }, onChange }));
    const again = await screen.findByRole('combobox', { name: 'List' });
    await within(again).findByRole('option', { name: 'Packing' });
    expect(again).toHaveDisplayValue('Packing');
  });

  it('reads back what its fields allow', () => {
    expect(parse({ title: 'Hi', count: 5, look: 'loud', isOn: true })).toEqual({
      title: 'Hi',
      count: 5,
      look: 'loud',
      isOn: true,
    });
  });

  it('gives the defaults for anything that is not settings at all', () => {
    for (const raw of [undefined, null, 'words', 7]) {
      expect(parse(raw)).toEqual({ title: 'Note', count: 3, look: 'plain', isOn: false });
    }
  });

  it('falls back field by field, keeping what is right', () => {
    expect(parse({ title: 9, count: 12, look: 'neon', isOn: 'yes', extra: 1 })).toEqual({
      title: 'Note',
      count: 3,
      look: 'plain',
      isOn: false,
    });
    expect(parse({ title: 'Kept', count: 2.5 })).toEqual({
      title: 'Kept',
      count: 3,
      look: 'plain',
      isOn: false,
    });
  });

  it('reads back what a tile follows and who it is narrowed to', () => {
    const linked = fieldSettings({
      defaults: { follow: '', people: [] as readonly number[] },
      fields: [
        { kind: 'follow', key: 'follow', label: 'Follow' },
        { kind: 'people', key: 'people', label: 'Who' },
      ],
    });
    expect(linked.parse({ follow: 'c-groceries', people: [2, 'x', 3.5, 4] })).toEqual({
      follow: 'c-groceries',
      people: [2, 4],
    });
    expect(linked.parse({ follow: 7, people: 'everyone' })).toEqual({ follow: '', people: [] });
  });

  it.each<{
    name: string;
    narrowed: { tags?: readonly string[]; units?: readonly Output['unit']['kind'][] };
    want: string[];
  }>([
    {
      name: 'every number and every pick to a field narrowed to nothing',
      narrowed: {},
      want: [
        'Money: Groceries',
        'Money: Camp fund',
        'Money: Money out against money in',
        'Fitness: Miles run',
      ],
    },
    { name: 'only the picks tagged so', narrowed: { tags: ['limit'] }, want: ['Money: Groceries'] },
    {
      name: 'only numbers in a unit',
      narrowed: { units: ['percent'] },
      want: ['Money: Groceries', 'Money: Camp fund', 'Money: Money out against money in'],
    },
  ])('offers $name', async ({ narrowed, want }) => {
    stubApi({ 'GET /people': () => personList(), 'GET /outputs': () => ({ outputs: shares }) });
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', ...narrowed }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: vi.fn() }), {
      modules: moneyAndFitness,
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    await within(linked).findByRole('option', { name: want[0] ?? '' });
    expect(optionsOf(linked)).toEqual(['Nothing: typed in below', ...want]);
  });

  it('links to one category of a share, and shows it picked when opened again', async () => {
    stubApi({ 'GET /people': () => personList(), 'GET /outputs': () => ({ outputs: shares }) });
    const onChange = vi.fn();
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    const { unmount } = renderUi(createElement(Settings, { settings: { follow: '' }, onChange }), {
      modules: moneyAndFitness,
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    await userEvent.selectOptions(
      linked,
      await within(linked).findByRole('option', { name: 'Money: Camp fund' }),
    );
    expect(screen.queryByRole('combobox', { name: 'Whose' })).toBeNull();
    expect(screen.queryByRole('combobox', { name: 'Over' })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    const saved = { key: 'money.share', picked: { category: ['9'] } };
    expect(onChange).toHaveBeenCalledWith({ follow: saved });
    unmount();
    renderUi(createElement(Settings, { settings: { follow: saved }, onChange }), {
      modules: moneyAndFitness,
    });
    const again = await screen.findByRole('combobox', { name: 'Linked to' });
    await within(again).findByRole('option', { name: 'Money: Camp fund' });
    expect(again).toHaveDisplayValue('Money: Camp fund');
  });

  it.each<{ name: string; stored: unknown; want: string | OutputAsk }>([
    { name: 'an old metric id', stored: 'money.limit.42', want: 'money.limit.42' },
    {
      name: 'a link to an output',
      stored: { key: 'fitness.miles', personId: 3, window: 'week' },
      want: outputAsk({ key: 'fitness.miles', personId: 3, window: 'week' }),
    },
    {
      name: 'a link with picks, keeping only words',
      stored: { key: 'money.spent', picked: { category: ['7', 8], bad: 'x' } },
      want: outputAsk({ key: 'money.spent', picked: { category: ['7'] } }),
    },
    {
      name: 'a link that drops a window and a person it cannot read',
      stored: { key: 'fitness.miles', personId: -1, window: 'decade' },
      want: outputAsk({ key: 'fitness.miles' }),
    },
    {
      name: 'a link day by day',
      stored: { key: 'fitness.workouts', window: 'month', byDay: true },
      want: outputAsk({ key: 'fitness.workouts', window: 'month', byDay: true }),
    },
    {
      name: 'a link whose day by day is not a yes',
      stored: { key: 'fitness.workouts', byDay: 'yes' },
      want: outputAsk({ key: 'fitness.workouts' }),
    },
    { name: 'a link with no key', stored: { personId: 3 }, want: '' },
    { name: 'a list', stored: ['fitness.miles'], want: '' },
  ])('reads back $name as what the tile follows', ({ stored, want }) => {
    const { parse: read } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Follow' }],
    });
    expect(read({ follow: stored })).toEqual({ follow: want });
  });

  it('links to an output for one of the family over the span picked', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs': () => ({
        outputs: [
          output({ personIds: [1, 2] }),
          output({
            key: 'goals.done',
            module: 'goals',
            label: 'Goals done',
            fields: [
              outputField({
                key: 'goal',
                label: 'Goal',
                help: '',
                kind: 'one',
                isRequired: true,
                choices: [],
              }),
            ],
          }),
        ],
      }),
    });
    const onChange = vi.fn();
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(within(linked).queryByRole('option', { name: 'goals: Goals done' })).toBeNull();
    await userEvent.selectOptions(linked, 'Fitness: Miles run');
    expect(screen.getByRole('combobox', { name: 'Over' })).toHaveValue('week');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Whose' }), 'Jo');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Over' }), 'This month');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({
      follow: { key: 'fitness.miles', personId: 2, window: 'month' },
    });
  });

  it('offers a day by day field only numbers kept day by day, this week or this month', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs': () => ({
        outputs: [
          output({ isByDay: false, personIds: [1, 2] }),
          output({ key: 'fitness.workouts', label: 'Workouts', personIds: [1, 2] }),
        ],
      }),
    });
    const onChange = vi.fn();
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', isByDay: true }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(within(linked).queryByRole('option', { name: 'Fitness: Miles run' })).toBeNull();
    await userEvent.selectOptions(linked, 'Fitness: Workouts');
    const over = screen.getByRole('combobox', { name: 'Over' });
    expect(
      within(over)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['This week', 'This month']);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({
      follow: { key: 'fitness.workouts', personId: 1, window: 'week', byDay: true },
    });
  });

  it.each<{ name: string; answer: () => Promise<{ outputs: Output[] }> }>([
    { name: 'is no longer offered', answer: () => Promise.resolve({ outputs: [] }) },
    { name: 'has not been read yet', answer: () => never },
  ])('keeps a link whose output $name when another setting is saved', async ({ answer }) => {
    stubApi({ 'GET /people': () => personList(), 'GET /outputs': answer });
    const onChange = vi.fn();
    const ask: OutputAsk = outputAsk({ key: 'fitness.miles', personId: 2, window: 'week' });
    const { Settings } = fieldSettings<{ title: string; follow: string | OutputAsk }>({
      defaults: { title: '', follow: '' },
      fields: [
        { kind: 'text', key: 'title', label: 'Title' },
        { kind: 'follow', key: 'follow', label: 'Linked to' },
      ],
    });
    renderUi(createElement(Settings, { settings: { title: '', follow: ask }, onChange }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    await userEvent.type(await screen.findByRole('textbox', { name: 'Title' }), 'Run');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ title: 'Run', follow: ask });
  });

  it.each<{ name: string; offered: Partial<Output>; whose: string[] | undefined }>([
    { name: 'one the server names', offered: { personIds: [1, 2] }, whose: ['Alex', 'Jo'] },
    {
      name: 'the household or one the server names',
      offered: { for: ['household', 'people'], personIds: [2] },
      whose: ['Everyone', 'Jo'],
    },
    { name: 'the household only', offered: { for: ['household'] }, whose: undefined },
  ])('asks whose for $name', async ({ offered, whose }) => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs': () => ({ outputs: [output(offered)] }),
    });
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: vi.fn() }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    await userEvent.selectOptions(
      await screen.findByRole('combobox', { name: 'Linked to' }),
      'Fitness: Miles run',
    );
    const asked = screen.queryByRole('combobox', { name: 'Whose' });
    expect(
      asked &&
        within(asked)
          .getAllByRole('option')
          .map((option) => option.textContent),
    ).toEqual(whose ?? null);
  });

  it('links a household number for nobody', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs': () => ({ outputs: [output({ for: ['household'], label: 'Stars' })] }),
    });
    const onChange = vi.fn();
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    await userEvent.selectOptions(
      await screen.findByRole('combobox', { name: 'Linked to' }),
      'Fitness: Stars',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ follow: { key: 'fitness.miles', window: 'week' } });
  });

  it('does not offer a number the server names nobody for', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /outputs': () => ({
        outputs: [output({}), output({ key: 'fitness.days', label: 'Days', personIds: [3] })],
      }),
    });
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: vi.fn() }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(await within(linked).findByRole('option', { name: 'Fitness: Days' })).toBeVisible();
    expect(within(linked).queryByRole('option', { name: 'Fitness: Miles run' })).toBeNull();
  });
});
