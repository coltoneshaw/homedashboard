import { describe, expect, it } from 'vitest';
import { fieldSettings } from './fieldSettings';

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
});
