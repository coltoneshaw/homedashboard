import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

interface Visit {
  day: string;
  starts: string;
}

const fields: readonly FormField<Visit>[] = [
  { kind: 'date', key: 'day', label: 'Day' },
  { kind: 'time', key: 'starts', label: 'Starts' },
];

describe('the clear buttons of an optional date and time', () => {
  it.each([
    { name: 'Clear the day', left: { day: '', starts: '09:30' } },
    { name: 'Clear the time', left: { day: '2026-12-24', starts: '' } },
  ])('"$name" is a named button and empties its field', async ({ name, left }) => {
    const onSubmit = vi.fn();
    function Sample() {
      const [draft, setDraft] = useState<Visit>({ day: '2026-12-24', starts: '09:30' });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }
    renderUi(<Sample />);
    await userEvent.click(screen.getByRole('button', { name }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith(left);
  });
});
