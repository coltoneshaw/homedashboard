import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

interface Draft {
  color: string;
}

const fields: readonly FormField<Draft>[] = [
  {
    kind: 'color',
    key: 'color',
    label: 'Dark color',
    swatches: [
      { name: 'Ink', value: '#1d1d27' },
      { name: 'Navy', value: '#2b3a67' },
      { name: 'Plum', value: '#4a2c5a' },
    ],
  },
];

function Picking({ start }: { start: string }) {
  const [draft, setDraft] = useState<Draft>({ color: start });
  return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={() => undefined} />;
}

describe('a color field with named swatches', () => {
  it('names each swatch and marks the picked one', () => {
    renderUi(<Picking start="#2b3a67" />);
    expect(screen.getByRole('radio', { name: 'Navy' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Plum' })).not.toBeChecked();
    expect(screen.queryByRole('textbox')).toBeNull();
  });

  it.each([
    ['ArrowRight', 'Ink'],
    ['ArrowLeft', 'Plum'],
  ])('with nothing picked, %s goes to %s', async (key, name) => {
    renderUi(<Picking start="#ffffff" />);
    screen.getByRole('radio', { name: 'Ink' }).focus();
    await userEvent.keyboard(`{${key}}`);
    expect(screen.getByRole('radio', { name })).toBeChecked();
  });

  it('moves from the picked swatch by arrow keys', async () => {
    renderUi(<Picking start="#2b3a67" />);
    screen.getByRole('radio', { name: 'Navy' }).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('radio', { name: 'Plum' })).toBeChecked();
  });
});
