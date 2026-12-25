import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

interface Pick {
  days: readonly string[];
}

const fields: readonly FormField<Pick>[] = [
  {
    kind: 'choices',
    key: 'days',
    label: 'Days',
    options: [
      { value: 'mon', label: 'Monday' },
      { value: 'tue', label: 'Tuesday' },
    ],
  },
];

function Sample({ start }: { start: readonly string[] }) {
  const [draft, setDraft] = useState<Pick>({ days: start });
  return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={() => undefined} />;
}

// Every row says whether it is picked with a check box, not by color or a mark on one row only.
describe('a choices field', () => {
  it.each([
    { name: 'none picked', start: [], monday: false, tuesday: false },
    { name: 'one picked', start: ['mon'], monday: true, tuesday: false },
    { name: 'both picked', start: ['mon', 'tue'], monday: true, tuesday: true },
  ])('$name: each row draws a check box in its state', ({ start, monday, tuesday }) => {
    renderUi(<Sample start={start} />);
    const rows = [
      { row: screen.getByRole('checkbox', { name: 'Monday' }), isPicked: monday },
      { row: screen.getByRole('checkbox', { name: 'Tuesday' }), isPicked: tuesday },
    ];
    for (const { row, isPicked } of rows) {
      expect(row).toHaveAttribute('aria-checked', String(isPicked));
      const box = row.querySelector('[style*="--checkbox-size"]');
      expect(box).not.toBeNull();
      expect(box?.hasAttribute('data-checked')).toBe(isPicked);
    }
  });

  // A list inside a form that scrolls would trap a finger on touch: the list
  // takes its full height and the form or its dialog scrolls alone.
  it('never scrolls inside its form', () => {
    renderUi(<Sample start={[]} />);
    const group = screen.getByRole('group', { name: 'Days' });
    expect(group.closest('.mantine-ScrollArea-root')).toBeNull();
  });

  it('carries the touch height class and toggles on a press', async () => {
    renderUi(<Sample start={[]} />);
    const row = screen.getByRole('checkbox', { name: 'Monday' });
    expect(row.className).toContain('tall');
    await userEvent.click(row);
    expect(row).toHaveAttribute('aria-checked', 'true');
  });
});
