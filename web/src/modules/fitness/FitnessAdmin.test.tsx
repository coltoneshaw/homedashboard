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
    { name: 'nothing saved is the normal 45 lb', saved: {}, unit: 'lb', bar: '45' },
    {
      name: 'kilograms with nothing saved is 20',
      saved: { weightUnit: 'kg' },
      unit: 'kg',
      bar: '20',
    },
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
      expect(screen.getByRole('textbox', { name: 'Barbell weight' })).toHaveValue(bar);
    });
  });

  it.each([
    { name: 'a bar typed in', act: 'type', typed: '30', barTenth: 300 },
    { name: 'the normal bar typed', act: 'type', typed: '45', barTenth: 0 },
    { name: 'the bar left empty', act: 'type', typed: '', barTenth: 0 },
    { name: 'the bar reset', act: 'reset', typed: '', barTenth: 0 },
  ])('saves the unit and $name', async ({ act, typed, barTenth }) => {
    const bodies: unknown[] = [];
    renderAdmin(fitnessModule, 'fitness', {
      api: server({ weightUnit: 'lb', barTenth: 350 }, bodies),
    });
    await waitFor(() => {
      expect(screen.getByRole('textbox', { name: 'Barbell weight' })).toHaveValue('35');
    });
    const bar = screen.getByRole('textbox', { name: 'Barbell weight' });
    if (act === 'reset') {
      await userEvent.click(screen.getByRole('button', { name: 'Reset to 45 lb' }));
      expect(bar).toHaveValue('45');
    } else {
      await userEvent.clear(bar);
      if (typed) await userEvent.type(bar, typed);
    }
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(bodies).toEqual([{ settings: { weightUnit: 'lb', barTenth } }]);
    });
  });

  it('steps up from the normal bar and offers the way back', async () => {
    const bodies: unknown[] = [];
    renderAdmin(fitnessModule, 'fitness', { api: server({}, bodies) });
    const bar = await screen.findByRole('textbox', { name: 'Barbell weight' });
    await waitFor(() => {
      expect(bar).toHaveValue('45');
    });
    expect(screen.queryByRole('button', { name: 'Reset to 45 lb' })).not.toBeInTheDocument();
    await userEvent.click(bar);
    await userEvent.keyboard('{ArrowUp}');
    expect(bar).toHaveValue('45.5');
    await userEvent.click(screen.getByRole('button', { name: 'Reset to 45 lb' }));
    expect(bar).toHaveValue('45');
    expect(screen.queryByRole('button', { name: 'Reset to 45 lb' })).not.toBeInTheDocument();
  });
});
