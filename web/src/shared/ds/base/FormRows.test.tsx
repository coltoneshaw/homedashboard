import type { ReactNode } from 'react';
import type * as Mantine from '@mantine/core';
import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Form } from './Form';
import type { FormField } from './Form';

// Mantine turns autosize off under test, so the textarea is swapped for one that shows the lines it was asked for.
vi.mock('@mantine/core', async (importOriginal) => {
  const real = await importOriginal<typeof Mantine>();
  const Textarea = ({
    minRows,
    label,
    id,
  }: {
    minRows?: number;
    label?: ReactNode;
    id?: string;
  }) => (
    <label>
      {label}
      <textarea id={id} data-min-rows={minRows} />
    </label>
  );
  return { ...real, Textarea };
});

interface Draft {
  words: string;
}

describe('the height of a textarea', () => {
  it.each([
    { name: 'two lines when rows is left out', rows: undefined, lines: '2' },
    { name: 'the rows given', rows: 12, lines: '12' },
  ])('is $name', ({ rows, lines }) => {
    const field: FormField<Draft> = {
      kind: 'textarea',
      key: 'words',
      label: 'Note',
      ...(rows !== undefined && { rows }),
    };
    renderUi(<Form fields={[field]} value={{ words: '' }} onChange={vi.fn()} onSubmit={vi.fn()} />);
    expect(screen.getByLabelText('Note')).toHaveAttribute('data-min-rows', lines);
  });
});
