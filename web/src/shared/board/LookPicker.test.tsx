import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Text } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { fieldSettings } from './fieldSettings';
import { defineWidget } from './widget';
import type { Placement } from './widget';

const user = userEvent.setup({ delay: null });

const looks = [
  { id: 'big', name: 'Big', Component: () => <Text>Drawn big</Text> },
  { id: 'small', name: 'Small', Component: () => <Text>Drawn small</Text> },
] as const;

const plain = defineWidget({
  id: 'test.looks',
  name: 'Looks',
  sizes: ['1x1'],
  parse: () => ({}),
  looks,
});

const titled = defineWidget({
  id: 'test.titled',
  name: 'Titled',
  sizes: ['1x1'],
  ...fieldSettings<{ title: string }>({
    defaults: { title: 'Hello' },
    fields: [{ kind: 'text', key: 'title', label: 'Title' }],
  }),
  looks,
});

const at = (settings?: unknown): Placement => ({
  id: 'tile-1',
  widget: plain.id,
  size: '1x1',
  ...(settings !== undefined && { settings }),
});

describe('a widget with looks', () => {
  it.each([
    { name: 'nothing kept draws the first', settings: undefined, shown: 'Drawn big' },
    { name: 'a kept look draws that look', settings: { look: 'small' }, shown: 'Drawn small' },
    {
      name: 'a removed look falls back to the first',
      settings: { look: 'gone' },
      shown: 'Drawn big',
    },
    {
      name: 'a look that is not a word falls back to the first',
      settings: { look: 3 },
      shown: 'Drawn big',
    },
  ])('$name', ({ settings, shown }) => {
    renderUi(<>{plain.render(at(settings))}</>);
    expect(screen.getByText(shown)).toBeVisible();
  });

  it('lists its looks, and a widget with one way lists none', () => {
    expect(plain.looks).toEqual([
      { id: 'big', name: 'Big' },
      { id: 'small', name: 'Small' },
    ]);
    const one = defineWidget({
      id: 'test.one',
      name: 'One',
      sizes: ['1x1'],
      parse: () => ({}),
      Component: () => null,
    });
    expect(one.looks).toEqual([]);
    expect(one.renderSettings).toBeUndefined();
  });
});

describe('picking a look', () => {
  it('shows each look with its name, redraws on a pick and keeps it on save', async () => {
    const onChange = vi.fn();
    const onDraft = vi.fn();
    renderUi(<>{plain.renderSettings?.(at(), onChange, onDraft)}</>);
    expect(screen.getByRole('radio', { name: 'Big' })).toBeChecked();
    expect(screen.getByText('Drawn small')).toBeInTheDocument();
    await user.click(screen.getByRole('radio', { name: 'Small' }));
    expect(onDraft).toHaveBeenLastCalledWith({ look: 'small' });
    expect(screen.getByRole('radio', { name: 'Small' })).toBeChecked();
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ look: 'small' });
  });

  it('keeps the look beside the widget own settings', async () => {
    const onChange = vi.fn();
    renderUi(<>{titled.renderSettings?.(at({ title: 'Hi', look: 'small' }), onChange)}</>);
    expect(screen.getByRole('radio', { name: 'Small' })).toBeChecked();
    await user.clear(screen.getByRole('textbox', { name: 'Title' }));
    await user.type(screen.getByRole('textbox', { name: 'Title' }), 'Bye');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(onChange).toHaveBeenCalledWith({ title: 'Bye', look: 'small' });
  });
});
