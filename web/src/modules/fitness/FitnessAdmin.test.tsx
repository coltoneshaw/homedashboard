import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin } from '@/test/renderModule';
import type { Stubs } from '@/test/stubApi';
import { moduleSettings } from '@/test/wireFixtures';
import { fitnessModule } from './module';

function server(saved: unknown, sent: unknown[]): Stubs {
  return {
    'GET /modules/{id}/settings': () => moduleSettings({ settings: saved }),
    'PUT /modules/{id}/settings': ({ body }) => {
      sent.push(body);
      return body;
    },
  };
}

describe('FitnessAdmin', () => {
  it.each([
    { name: 'nothing saved', saved: {}, unit: 'lb', bar: '' },
    {
      name: 'kilograms on a 15 kg bar',
      saved: { weightUnit: 'kg', barTenth: 150 },
      unit: 'kg',
      bar: '15',
    },
    {
      name: 'a bar too heavy comes down to the most, as the server reads it',
      saved: { weightUnit: 'lb', barTenth: 9000 },
      unit: 'lb',
      bar: '60',
    },
    {
      name: 'a bar too light comes up to the least',
      saved: { weightUnit: 'lb', barTenth: 10 },
      unit: 'lb',
      bar: '5',
    },
  ])('shows what is saved: $name', async ({ saved, unit, bar }) => {
    renderAdmin(fitnessModule, 'fitness', { api: server(saved, []) });
    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Fitness' })).toBeVisible();
      expect(screen.getByRole('combobox', { name: 'Weight unit' })).toHaveValue(unit);
      expect(screen.getByRole('textbox', { name: 'Bar' })).toHaveValue(bar);
    });
  });

  it.each([
    { name: 'a bar typed in', typed: '35', sent: { weightUnit: 'lb', barTenth: 350 } },
    { name: 'the bar left empty', typed: '', sent: { weightUnit: 'lb', barTenth: 0 } },
  ])('saves the unit and $name', async ({ typed, sent }) => {
    const bodies: unknown[] = [];
    renderAdmin(fitnessModule, 'fitness', {
      api: server({ weightUnit: 'lb', barTenth: 450 }, bodies),
    });
    await waitFor(() => {
      expect(screen.getByRole('textbox', { name: 'Bar' })).toHaveValue('45');
    });
    const bar = screen.getByRole('textbox', { name: 'Bar' });
    await userEvent.clear(bar);
    if (typed) await userEvent.type(bar, typed);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(bodies).toEqual([{ settings: sent }]);
    });
  });
});
