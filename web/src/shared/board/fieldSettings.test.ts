import { screen, within } from '@testing-library/react';
import { createElement } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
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
});
