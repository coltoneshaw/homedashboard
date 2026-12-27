import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleSettings as settingsAnswer } from '@/test/wireFixtures';
import { moduleSettings } from './moduleSettings';

interface Tried {
  mode: string;
  isOn: boolean;
  minutes: number;
  barTenth: number;
  /**
  Kept by the module, asked by no field.
  */
  kept: string;
}

const tried = moduleSettings<Tried>('tried', {
  defaults: { mode: 'one', isOn: false, minutes: 30, barTenth: 0, kept: 'default' },
  fields: [
    { kind: 'select', key: 'mode', label: 'Mode', options: ['one', 'two'] },
    { kind: 'switch', key: 'isOn', label: 'On' },
    { kind: 'number', key: 'minutes', label: 'Minutes', min: 5, max: 180 },
    { kind: 'amount', key: 'barTenth', label: 'Bar', min: 5, max: 60, scale: 10 },
  ],
});

describe('moduleSettings parse', () => {
  it.each([
    { name: 'nothing stored', stored: undefined, read: {} },
    { name: 'not an object', stored: 'two', read: {} },
    {
      name: 'each kept as stored',
      stored: { mode: 'two', isOn: true, minutes: 45, barTenth: 350 },
      read: { mode: 'two', isOn: true, minutes: 45, barTenth: 350 },
    },
    {
      name: 'a wrong value is its default, the rest kept',
      stored: { mode: 'three', isOn: 'yes', minutes: 45 },
      read: { minutes: 45 },
    },
    { name: 'a number out of range is its default', stored: { minutes: 999 }, read: {} },
    { name: 'a number sent as text is its default', stored: { minutes: '45' }, read: {} },
    {
      name: 'an amount too heavy comes to the most',
      stored: { barTenth: 9000 },
      read: { barTenth: 600 },
    },
    {
      name: 'an amount too light comes to the least',
      stored: { barTenth: 10 },
      read: { barTenth: 50 },
    },
    { name: 'an amount not whole is its default', stored: { barTenth: 12.5 }, read: {} },
  ])('$name', ({ stored, read }) => {
    expect(tried.parse(stored)).toEqual({
      mode: 'one',
      isOn: false,
      minutes: 30,
      barTenth: 0,
      kept: 'default',
      ...read,
    });
  });
});

describe('moduleSettings form', () => {
  it('saves only the keys it asks, so a saved key no field asks is kept', async () => {
    const bodies: unknown[] = [];
    stubApi({
      'GET /modules/{id}/settings': () =>
        settingsAnswer({ settings: { mode: 'two', kept: 'saved' } }),
      'PUT /modules/{id}/settings': ({ body }) => {
        bodies.push(body);
        return body;
      },
    });
    renderUi(<tried.SettingsForm />);
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'Mode' })).toHaveValue('two');
    });
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(bodies).toEqual([
        { settings: { mode: 'two', isOn: false, minutes: 30, barTenth: 0 } },
      ]);
    });
  });
});
