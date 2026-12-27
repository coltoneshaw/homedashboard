import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement } from 'react';
import { describe, expect, it, vi } from 'vitest';
import type { Output, OutputAsk } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { fieldSettings } from './fieldSettings';
import type { Metric } from './metric';
import { defineModule } from './module';

/**
A made-up number some module publishes, read as it stands.
*/
function thing(id: string, name: string, kind: string): Metric {
  return {
    id,
    name,
    group: 'Design',
    kind,
    reading: { percent: 40, value: 40, unit: { kind: 'percent' }, words: 'of the way' },
  };
}

// A module that publishes two kinds of number, with no server to ask.
const publishing = defineModule({
  id: 'design',
  name: 'Design',
  metrics: {
    queryKey: ['design', 'metrics'],
    read: () =>
      Promise.resolve([
        thing('design.thing.jar', 'Marble jar', 'jar'),
        thing('design.thing.cap', 'Screen time', 'cap'),
      ]),
  },
});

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

const output = (overrides: Partial<Output>): Output => ({
  key: 'fitness.miles',
  module: 'fitness',
  label: 'Miles run',
  blurb: '',
  kind: 'number',
  for: ['people'],
  isParentsOnly: false,
  fields: [],
  unit: { kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 },
  shape: 'total',
  windows: ['today', 'week', 'month', 'year'],
  isByDay: true,
  ...overrides,
});

describe('fieldSettings', () => {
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

  it('offers only the kinds of number a follow field is narrowed to', async () => {
    const { Settings } = fieldSettings({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', kinds: ['cap'] }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: () => undefined }), {
      modules: [publishing],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(within(linked).getByRole('option', { name: 'Design: Screen time' })).toBeInTheDocument();
    expect(within(linked).queryByRole('option', { name: 'Design: Marble jar' })).toBeNull();
  });

  it('offers every number there is to a follow field of no kind', async () => {
    const { Settings } = fieldSettings({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to' }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: () => undefined }), {
      modules: [publishing],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(
      within(linked)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['Nothing: typed in below', 'Design: Marble jar', 'Design: Screen time']);
  });

  it.each<{ name: string; stored: unknown; want: string | OutputAsk }>([
    { name: 'an old metric id', stored: 'money.limit.42', want: 'money.limit.42' },
    {
      name: 'a link to an output',
      stored: { key: 'fitness.miles', personId: 3, window: 'week' },
      want: { key: 'fitness.miles', personId: 3, window: 'week' },
    },
    {
      name: 'a link with picks, keeping only words',
      stored: { key: 'money.spent', picked: { category: ['7', 8], bad: 'x' } },
      want: { key: 'money.spent', picked: { category: ['7'] } },
    },
    {
      name: 'a link that drops a window and a person it cannot read',
      stored: { key: 'fitness.miles', personId: -1, window: 'decade' },
      want: { key: 'fitness.miles' },
    },
    { name: 'a link with no key', stored: { personId: 3 }, want: '' },
    { name: 'a list', stored: ['fitness.miles'], want: '' },
  ])('reads back $name as what the tile follows', ({ stored, want }) => {
    const { parse: read } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Follow', offersOutputs: true }],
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
              { key: 'goal', label: 'Goal', help: '', kind: 'one', isRequired: true, choices: [] },
            ],
          }),
        ],
      }),
    });
    const onChange = vi.fn();
    const { Settings } = fieldSettings<{ follow: string | OutputAsk }>({
      defaults: { follow: '' },
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', offersOutputs: true }],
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

  it.each<{ name: string; answer: () => Promise<{ outputs: Output[] }> }>([
    { name: 'is no longer offered', answer: () => Promise.resolve({ outputs: [] }) },
    { name: 'has not been read yet', answer: () => never },
  ])('keeps a link whose output $name when another setting is saved', async ({ answer }) => {
    stubApi({ 'GET /people': () => personList(), 'GET /outputs': answer });
    const onChange = vi.fn();
    const ask: OutputAsk = { key: 'fitness.miles', personId: 2, window: 'week' };
    const { Settings } = fieldSettings<{ title: string; follow: string | OutputAsk }>({
      defaults: { title: '', follow: '' },
      fields: [
        { kind: 'text', key: 'title', label: 'Title' },
        { kind: 'follow', key: 'follow', label: 'Linked to', offersOutputs: true },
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
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', offersOutputs: true }],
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
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', offersOutputs: true }],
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
      fields: [{ kind: 'follow', key: 'follow', label: 'Linked to', offersOutputs: true }],
    });
    renderUi(createElement(Settings, { settings: { follow: '' }, onChange: vi.fn() }), {
      modules: [defineModule({ id: 'fitness', name: 'Fitness' })],
    });
    const linked = await screen.findByRole('combobox', { name: 'Linked to' });
    expect(await within(linked).findByRole('option', { name: 'Fitness: Days' })).toBeVisible();
    expect(within(linked).queryByRole('option', { name: 'Fitness: Miles run' })).toBeNull();
  });
});
