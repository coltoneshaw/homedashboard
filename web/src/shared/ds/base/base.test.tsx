import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WhoDialog } from '../people/WhoDialog';
import { Badge } from './Badge';
import { Button } from './Button';
import { Callout } from './Callout';
import { DataTable } from './DataTable';
import { ConfirmDialog } from './Dialog';
import { Form } from './Form';
import type { FormField } from './Form';
import { IconButton } from './IconButton';
import { Panel } from './Panel';
import { Text } from './Text';
import { Title } from './Title';

function drawn(text: string) {
  return screen.getByText(text).closest('[data-variant]');
}

describe('the bases', () => {
  it('draws each kind of button as a button a person can press', () => {
    renderUi(
      <>
        <Button>Sunday reset</Button>
        <Button kind="family">Add a goal</Button>
        <Button kind="quiet">Our year</Button>
        <Button kind="soft-danger">Revoke</Button>
      </>,
    );
    for (const name of ['Sunday reset', 'Add a goal', 'Our year', 'Revoke']) {
      expect(screen.getByRole('button', { name })).toBeEnabled();
    }
  });

  it('draws the quiet ones as outlines and leaves the rest filled', () => {
    renderUi(
      <>
        <Button>Main</Button>
        <Button kind="quiet">Other</Button>
        <Badge tone="plain">On track</Badge>
        <Badge tone="attention">Behind</Badge>
      </>,
    );
    expect(drawn('Main')).toBeNull();
    expect(drawn('Other')).toHaveAttribute('data-variant', 'default');
    expect(drawn('On track')).toHaveAttribute('data-variant', 'default');
    expect(drawn('Behind')).toBeNull();
  });

  it('announces an error as an alert and anything else as a status', () => {
    renderUi(
      <>
        <Callout kind="error" title="That did not save">
          That PIN is already taken.
        </Callout>
        <Callout kind="success" title="Saved" />
      </>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('That PIN is already taken.');
    expect(screen.getByRole('status')).toHaveTextContent('Saved');
  });

  it('draws words, a heading and a box, and a box that is a link stays a link', () => {
    renderUi(
      <Panel kind="outlined" component="a" href="/admin/people">
        <Title order={3}>People</Title>
        <Text size="sm" tone="quiet">
          Names and PINs.
        </Text>
      </Panel>,
    );
    expect(screen.getByRole('link', { name: /People/ })).toHaveAttribute('href', '/admin/people');
    expect(screen.getByRole('heading', { level: 3, name: 'People' })).toBeVisible();
    expect(screen.getByText('Names and PINs.')).toBeVisible();
  });

  it('names an icon button by its label', () => {
    renderUi(<IconButton label="One more milk">+</IconButton>);
    expect(screen.getByRole('button', { name: 'One more milk' })).toBeEnabled();
  });

  it('draws a table from its columns, with the actions for each row, and says when it is empty', () => {
    const columns = [{ header: 'What', cell: (item: { name: string }) => item.name }];
    const { unmount } = renderUi(
      <DataTable
        columns={columns}
        rows={[{ name: 'Milk' }]}
        rowKey={(item) => item.name}
        minWidth={200}
        actions={(item) => <IconButton label={`One more ${item.name}`}>+</IconButton>}
      />,
    );
    expect(screen.getByRole('columnheader', { name: 'What' })).toBeVisible();
    expect(screen.getByRole('cell', { name: 'Milk' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'One more Milk' })).toBeVisible();
    unmount();
    renderUi(
      <DataTable
        columns={columns}
        rows={[]}
        rowKey={(item) => item.name}
        minWidth={200}
        empty="Nothing here yet."
      />,
    );
    expect(screen.getByText('Nothing here yet.')).toBeVisible();
  });

  it('asks before it does, and does only on yes', async () => {
    const onConfirm = vi.fn();
    const onClose = vi.fn();
    renderUi(
      <ConfirmDialog
        opened
        title="Remove Winnie?"
        confirmLabel="Remove"
        onConfirm={onConfirm}
        onClose={onClose}
      >
        This cannot be undone.
      </ConfirmDialog>,
    );
    expect(await screen.findByRole('dialog', { name: 'Remove Winnie?' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Keep it' }));
    expect(onConfirm).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: 'Remove' }));
    expect(onConfirm).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it('checks a form only once it is submitted, and hands back a draft that is right', async () => {
    interface Plant {
      name: string;
      days: number;
    }
    const fields: readonly FormField<Plant>[] = [
      { kind: 'text', key: 'name', label: 'Name', isRequired: true },
      { kind: 'number', key: 'days', label: 'Days', min: 1, max: 30 },
    ];
    const onSubmit = vi.fn();
    function Sample() {
      const [draft, setDraft] = useState<Plant>({ name: '', days: 3 });
      return (
        <Form
          fields={fields}
          value={draft}
          onChange={setDraft}
          onSubmit={onSubmit}
          submitLabel="Add the plant"
          error="There is already a plant called Fern."
        />
      );
    }
    renderUi(<Sample />);
    // Nothing is marked wrong before the first try.
    expect(screen.queryByText('Name is needed')).toBeNull();
    expect(screen.getByRole('alert')).toHaveTextContent('There is already a plant called Fern.');

    await userEvent.click(screen.getByRole('button', { name: 'Add the plant' }));
    expect(screen.getByText('Name is needed')).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();

    await userEvent.type(screen.getByRole('textbox', { name: /Name/ }), 'Fig');
    await userEvent.click(screen.getByRole('button', { name: 'Add the plant' }));
    expect(onSubmit).toHaveBeenCalledWith({ name: 'Fig', days: 3 });
  });

  it('asks who with faces, and closes on a tap', async () => {
    const onPick = vi.fn();
    const onClose = vi.fn();
    renderUi(
      <WhoDialog
        opened
        title="Who did it?"
        people={[
          { id: 3, name: 'Philip', color: '#9be7b8' },
          { id: 4, name: 'Winston', color: '#cbb8ff' },
        ]}
        onPick={onPick}
        onClose={onClose}
      />,
    );
    expect(await screen.findByRole('dialog', { name: 'Who did it?' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: /Winston/ }));
    expect(onPick).toHaveBeenCalledWith(4);
    expect(onClose).toHaveBeenCalledOnce();
  });
});
