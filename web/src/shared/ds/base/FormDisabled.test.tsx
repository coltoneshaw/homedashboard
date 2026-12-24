import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

interface Draft {
  words: string;
}

function setup(field: FormField<Draft>) {
  const seen: Draft[] = [];
  function Sample() {
    const [draft, setDraft] = useState<Draft>({ words: 'Kept' });
    seen.push(draft);
    return <Form fields={[field]} value={draft} onChange={setDraft} onSubmit={vi.fn()} />;
  }
  renderUi(<Sample />);
  return () => seen.at(-1)?.words;
}

describe('a disabled word field', () => {
  it.each([
    { name: 'text', field: { kind: 'text' as const } },
    { name: 'textarea', field: { kind: 'textarea' as const } },
    { name: 'a key', field: { kind: 'secret' as const, isKey: true } },
  ])('is read as disabled and is not changed by typing: $name', async ({ field }) => {
    const last = setup({ ...field, key: 'words', label: 'Note', isDisabled: true });
    const box = screen.getByLabelText('Note');
    expect(box).toBeDisabled();
    await userEvent.type(box, 'more');
    expect(last()).toBe('Kept');
  });
});

describe('the most a word field holds', () => {
  it.each([{ kind: 'text' as const }, { kind: 'textarea' as const }])(
    'stops $kind at maxLength',
    async ({ kind }) => {
      const last = setup({ kind, key: 'words', label: 'Note', maxLength: 6 });
      const box = screen.getByLabelText('Note');
      await userEvent.clear(box);
      await userEvent.type(box, 'abcdefghij');
      expect(box).toHaveAttribute('maxlength', '6');
      expect(last()).toBe('abcdef');
    },
  );
});
