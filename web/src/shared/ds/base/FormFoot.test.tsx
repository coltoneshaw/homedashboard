import { screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from './Button';
import { Form } from './Form';
import type { FormField } from './Form';

interface Draft {
  name: string;
}
const fields: readonly FormField<Draft>[] = [{ kind: 'text', key: 'name', label: 'Name' }];

function foot(options: { hasCancel: boolean; hasStart: boolean }) {
  renderUi(
    <Form
      fields={fields}
      value={{ name: 'Wren' }}
      onChange={vi.fn()}
      onSubmit={vi.fn()}
      submitLabel="Rename"
      {...(options.hasCancel && { onCancel: vi.fn() })}
      {...(options.hasStart && { footStart: <Button kind="soft-danger">Remove</Button> })}
    />,
  );
  return screen.getAllByRole('button').map((button) => button.textContent);
}

describe('the foot of a form', () => {
  it.each([
    { name: 'all three', hasCancel: true, hasStart: true, order: ['Remove', 'Cancel', 'Rename'] },
    { name: 'a cancel', hasCancel: true, hasStart: false, order: ['Cancel', 'Rename'] },
    { name: 'a remove only', hasCancel: false, hasStart: true, order: ['Remove', 'Rename'] },
    { name: 'the main action only', hasCancel: false, hasStart: false, order: ['Rename'] },
  ])(
    'with $name keeps the destructive button first and the main action last',
    ({ order, ...options }) => {
      expect(foot(options)).toEqual(order);
    },
  );

  it('keeps the destructive button and Cancel together, apart from the main action', () => {
    foot({ hasCancel: true, hasStart: true });
    const rename = screen.getByRole('button', { name: 'Rename' });
    const together = screen.getByRole('button', { name: 'Remove' }).parentElement?.parentElement;
    if (!together) throw new TypeError('no foot row');
    expect(within(together).getByRole('button', { name: 'Cancel' })).toBeVisible();
    expect(together).not.toContainElement(rename);
    expect(rename).toHaveAttribute('type', 'submit');
  });
});
