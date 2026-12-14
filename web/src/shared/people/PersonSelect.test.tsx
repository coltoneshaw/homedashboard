import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import type { Person } from '@/lib/wire';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { PersonSelect } from './PersonSelect';

interface FormProperties {
  only?: Person['role'];
  start?: number | null;
}

function Form({ only, start = null }: FormProperties) {
  const [personId, setPersonId] = useState<number | null>(start);
  return (
    <>
      <PersonSelect
        label="Who does it"
        value={personId}
        onChange={setPersonId}
        only={only}
        clearable
      />
      <p>Chosen: {personId ?? 'nobody'}</p>
    </>
  );
}

describe('PersonSelect', () => {
  it('offers the family and reports the one picked', async () => {
    stubApi();
    renderUi(<Form />, { theme: 'admin' });
    const input = screen.getByRole('combobox', { name: 'Who does it' });
    await screen.findByPlaceholderText('Pick someone');
    await userEvent.click(input);
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      'Colton',
      'Haley',
      'Philip',
      'Winston',
    ]);
    await userEvent.click(screen.getByRole('option', { name: 'Winston' }));
    expect(screen.getByText('Chosen: 4')).toBeInTheDocument();
    expect(input).toHaveValue('Winston');
  });

  it('offers only kids when asked', async () => {
    stubApi();
    renderUi(<Form only="kid" />, { theme: 'admin' });
    await screen.findByPlaceholderText('Pick someone');
    await userEvent.click(screen.getByRole('combobox', { name: 'Who does it' }));
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      'Philip',
      'Winston',
    ]);
  });

  it('shows who is chosen already', async () => {
    stubApi();
    renderUi(<Form start={2} />, { theme: 'admin' });
    const input = screen.getByRole('combobox', { name: 'Who does it' });
    await screen.findByPlaceholderText('Pick someone');
    expect(input).toHaveValue('Haley');
  });

  it('says so when the family cannot be loaded', async () => {
    stubApi({ 'GET /api/v1/people': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Form />, { theme: 'admin' });
    expect(
      await screen.findByText('Could not load the family: Database is down'),
    ).toBeInTheDocument();
  });
});
