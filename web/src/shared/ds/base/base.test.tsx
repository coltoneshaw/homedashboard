import { rem } from '@mantine/core';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react';
import { IconLock } from '@tabler/icons-react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { WhoDialog } from '../people/WhoDialog';
import { Badge } from './Badge';
import { Button } from './Button';
import { Callout } from './Callout';
import { DataTable } from './DataTable';
import { ConfirmDialog, Dialog } from './Dialog';
import { Expander } from './Expander';
import { Figure } from './Figure';
import { Filters } from './Filters';
import { Form } from './Form';
import type { FormField } from './Form';
import { Icon } from './Icon';
import { IconButton } from './IconButton';
import { NumberField } from './NumberField';
import { NumbersHiddenContext } from './numbersHidden';
import { Panel } from './Panel';
import { SidePanel } from './SidePanel';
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

  it('draws the hero icon at 150px', () => {
    renderUi(<Icon of={IconLock} size="hero" label="Weather" />);
    const icon = screen.getByRole('img', { name: 'Weather' });
    // A CSS variable, not the width attribute, which takes no calc().
    expect(icon.style.getPropertyValue('--icon-size')).toBe(rem(150));
  });

  it('draws a number box with its label and keeps the value', () => {
    renderUi(<NumberField label="Servings" defaultValue={4} />);
    expect(screen.getByRole('textbox', { name: 'Servings' })).toHaveValue('4');
  });

  it('names an icon button by its label', () => {
    renderUi(<IconButton label="One more milk">+</IconButton>);
    expect(screen.getByRole('button', { name: 'One more milk' })).toBeEnabled();
  });

  it.each([
    { kind: 'float', label: 'Settings for Dinner' },
    { kind: 'float-danger', label: 'Remove Dinner' },
  ] as const)(
    'draws a $kind icon button as a button named by its label',
    async ({ kind, label }) => {
      const pressed: string[] = [];
      renderUi(
        <IconButton
          kind={kind}
          icon={IconLock}
          label={label}
          onClick={() => {
            pressed.push(label);
          }}
        />,
      );
      await userEvent.click(screen.getByRole('button', { name: label }));
      expect(pressed).toEqual([label]);
    },
  );

  it('passes over an icon that is decoration and names one that stands alone', () => {
    renderUi(
      <>
        <Icon of={IconLock} tone="quiet" />
        <Icon of={IconLock} tone="active" label="Locked" />
        <IconButton kind="soft" icon={IconLock} label="Only mine" isActive />
      </>,
    );
    expect(screen.getAllByRole('img')).toHaveLength(1);
    expect(screen.getByRole('img', { name: 'Locked' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Only mine' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it.each(['float', 'float-danger'] as const)(
    'draws an off %s with no inline color, so the off state in its class can fade the mark',
    (kind) => {
      renderUi(<IconButton kind={kind} icon={IconLock} label="Smaller" disabled />);
      const button = screen.getByRole('button', { name: 'Smaller' });
      expect(button).toBeDisabled();
      expect(button.style.color).toBe('');
      expect(button.getAttribute('style') ?? '').not.toMatch(/(^|;)\s*color\s*:/);
    },
  );

  it('keeps an icon on every line of a list answering, and one that cannot be used not', async () => {
    const pressed: string[] = [];
    renderUi(
      <>
        <IconButton
          kind="soft"
          label="Change milk"
          onClick={() => {
            pressed.push('milk');
          }}
        >
          +
        </IconButton>
        <IconButton
          kind="soft"
          label="Change eggs"
          disabled
          onClick={() => {
            pressed.push('eggs');
          }}
        >
          +
        </IconButton>
      </>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Change milk' }));
    expect(screen.getByRole('button', { name: 'Change eggs' })).toBeDisabled();
    expect(pressed).toEqual(['milk']);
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

  it('opens a row of a table, and lets the reader choose the columns of one with a name', async () => {
    const opened = vi.fn();
    renderUi(
      <DataTable
        name="test-stock"
        columns={[
          { header: 'What', cell: (item: { name: string }) => item.name, isRowHeader: true },
          { header: 'Where', cell: () => 'Fridge' },
          { header: 'Since', cell: () => 'Monday', isHiddenAtFirst: true },
        ]}
        rows={[{ name: 'Milk' }]}
        rowKey={(item) => item.name}
        minWidth={200}
        onOpen={opened}
        toolbar={<Text>Over the table</Text>}
      />,
    );
    expect(screen.getByText('Over the table')).toBeVisible();
    expect(screen.queryByRole('columnheader', { name: 'Since' })).toBeNull();
    await userEvent.click(screen.getByRole('rowheader', { name: 'Milk' }));
    expect(opened).toHaveBeenCalledWith({ name: 'Milk' });

    await userEvent.click(screen.getByRole('button', { name: 'Columns' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Since, hidden' }));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Where, shown' }));
    expect(screen.getByRole('columnheader', { name: 'Since' })).toBeVisible();
    expect(screen.queryByRole('columnheader', { name: 'Where' })).toBeNull();
  });

  it('narrows with words, one choice or several, and clears when it can', async () => {
    const narrowed = vi.fn();
    const cleared = vi.fn();
    renderUi(
      <Filters
        fields={[
          { kind: 'search', key: 'q', label: 'Search' },
          {
            kind: 'pick',
            key: 'shop',
            label: 'Shop',
            any: 'Every shop',
            options: [{ value: 'market', label: 'The market' }],
          },
          {
            kind: 'many',
            key: 'aisle',
            label: 'Aisle',
            options: [
              { value: 'fridge', label: 'Fridge' },
              { value: 'pantry', label: 'Pantry' },
            ],
          },
        ]}
        value={{ q: '', shop: '', aisle: ['fridge'] }}
        onChange={narrowed}
        onClear={cleared}
      />,
    );
    await userEvent.type(screen.getByRole('textbox', { name: 'Search' }), 'm');
    expect(narrowed).toHaveBeenLastCalledWith('q', 'm');
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Shop' }), 'The market');
    expect(narrowed).toHaveBeenLastCalledWith('shop', 'market');
    await userEvent.click(screen.getByRole('combobox', { name: 'Aisle' }));
    await userEvent.click(await screen.findByRole('option', { name: 'Pantry', hidden: true }));
    expect(narrowed).toHaveBeenLastCalledWith('aisle', ['fridge', 'pantry']);
    await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
    expect(cleared).toHaveBeenCalledOnce();
  });

  it('shows one thing beside the page in a panel that is resized and closed', async () => {
    const closed = vi.fn();
    renderUi(
      <SidePanel name="test-panel" opened onClose={closed} title="Milk">
        Two in the fridge.
      </SidePanel>,
    );
    const panel = await screen.findByRole('dialog', { name: 'Milk' });
    expect(panel).toHaveTextContent('Two in the fridge.');
    const edge = screen.getByRole('separator', { name: 'Resize the panel' });
    const before = Number(edge.getAttribute('aria-valuenow'));
    edge.focus();
    await userEvent.keyboard('{ArrowLeft}');
    expect(Number(edge.getAttribute('aria-valuenow'))).toBeGreaterThan(before);
    await userEvent.click(screen.getByRole('button', { name: 'Close the panel' }));
    expect(closed).toHaveBeenCalledOnce();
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

  it.each([
    {
      name: 'a refusal stays open and says why',
      answer: () => Promise.reject(new Error('Kids bought it.')),
      closes: false,
    },
    { name: 'a promise that resolves closes', answer: () => Promise.resolve(), closes: true },
  ])('the question: $name', async ({ answer, closes }) => {
    const onClose = vi.fn();
    renderUi(
      <ConfirmDialog
        opened
        title="Remove it?"
        confirmLabel="Remove"
        onConfirm={answer}
        onClose={onClose}
      >
        This cannot be undone.
      </ConfirmDialog>,
    );
    const dialog = await screen.findByRole('dialog', { name: 'Remove it?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    if (closes) {
      await waitFor(() => {
        expect(onClose).toHaveBeenCalled();
      });
    } else {
      expect(await within(dialog).findByRole('alert')).toHaveTextContent('Kids bought it.');
      expect(onClose).not.toHaveBeenCalled();
    }
  });

  it('keeps focus in the question after a refusal', async () => {
    renderUi(
      <ConfirmDialog
        opened
        title="Remove it?"
        confirmLabel="Remove"
        onConfirm={() => Promise.reject(new Error('Kids bought it.'))}
        onClose={vi.fn()}
      >
        This cannot be undone.
      </ConfirmDialog>,
    );
    const dialog = await screen.findByRole('dialog', { name: 'Remove it?' });
    const remove = within(dialog).getByRole('button', { name: 'Remove' });
    await userEvent.click(remove);
    await within(dialog).findByRole('alert');
    expect(remove).toBeEnabled();
    expect(dialog).toContainElement(document.activeElement as HTMLElement);
  });

  it('does not show a refusal that arrives after the question was put away', async () => {
    const answers: ((error: Error) => void)[] = [];
    function Asking() {
      const [opened, setOpened] = useState(true);
      return (
        <>
          <button
            type="button"
            onClick={() => {
              setOpened(true);
            }}
          >
            Ask again
          </button>
          <ConfirmDialog
            opened={opened}
            title="Remove it?"
            confirmLabel="Remove"
            onConfirm={() =>
              new Promise<void>((_resolve, reject) => {
                answers.push(reject);
              })
            }
            onClose={() => {
              setOpened(false);
            }}
          >
            This cannot be undone.
          </ConfirmDialog>
        </>
      );
    }
    renderUi(<Asking />);
    const dialog = await screen.findByRole('dialog', { name: 'Remove it?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Remove' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Keep it' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    act(() => {
      answers[0]?.(new Error('Old sentence.'));
    });
    await userEvent.click(screen.getByRole('button', { name: 'Ask again' }));
    const again = await screen.findByRole('dialog', { name: 'Remove it?' });
    expect(within(again).queryByText('Old sentence.')).not.toBeInTheDocument();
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

  it('picks several people by their faces in a form', async () => {
    interface Trip {
      who: readonly number[];
    }
    const fields: readonly FormField<Trip>[] = [
      {
        kind: 'people',
        key: 'who',
        label: 'Who is going',
        people: [
          { id: 1, name: 'Alex', color: 'blue' },
          { id: 2, name: 'Jo', color: 'pink' },
        ],
      },
    ];
    const onSubmit = vi.fn();
    function Sample() {
      const [draft, setDraft] = useState<Trip>({ who: [1] });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }
    renderUi(<Sample />);
    expect(screen.getByRole('button', { name: 'Alex' })).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Jo' }));
    await userEvent.click(screen.getByRole('button', { name: 'Alex' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({ who: [2] });
  });

  it('asks for a day and a time as plain strings, and refuses them empty when required', async () => {
    interface Visit {
      day: string;
      starts: string;
    }
    const fields: readonly FormField<Visit>[] = [
      { kind: 'date', key: 'day', label: 'Day', isRequired: true },
      { kind: 'time', key: 'starts', label: 'Starts', isRequired: true },
    ];
    const onSubmit = vi.fn();
    function Sample() {
      const [draft, setDraft] = useState<Visit>({ day: '', starts: '' });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }
    renderUi(<Sample />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(screen.getByText('Day is needed')).toBeVisible();
    expect(screen.getByText('Starts is needed')).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();

    await userEvent.type(screen.getByRole('textbox', { name: /Day/ }), '2026-12-24');
    await userEvent.tab();
    const [hours, minutes] = screen.getAllByRole('spinbutton');
    if (!hours || !minutes) throw new Error('The time has no hour and minute boxes');
    await userEvent.type(hours, '09');
    await userEvent.type(minutes, '30');
    // The clock reads 12 hour: the morning is picked, and the value is still 24 hour.
    const period = document.querySelector<HTMLInputElement>('[data-am-pm]');
    if (!period) throw new Error('The time has no morning or evening box');
    await userEvent.click(period);
    await userEvent.keyboard('[KeyA]');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({ day: '2026-12-24', starts: '09:30' });
  });

  it('draws every field of paired fields in a row, two by two', () => {
    interface Times {
      a: string;
      b: string;
      c: string;
      d: string;
    }
    const fields: readonly FormField<Times>[] = [
      { kind: 'time', key: 'a', label: 'First', isPaired: true },
      { kind: 'time', key: 'b', label: 'Second', isPaired: true },
      { kind: 'time', key: 'c', label: 'Third', isPaired: true },
      { kind: 'time', key: 'd', label: 'Fourth' },
    ];
    renderUi(
      <Form
        fields={fields}
        value={{ a: '', b: '', c: '', d: '' }}
        onChange={vi.fn()}
        onSubmit={vi.fn()}
      />,
    );
    for (const label of ['First', 'Second', 'Third', 'Fourth']) {
      expect(screen.getByText(label)).toBeVisible();
    }
  });

  it('does not ask a day or time that does not apply', async () => {
    interface Visit {
      isAllDay: boolean;
      starts: string;
    }
    const fields: readonly FormField<Visit>[] = [
      { kind: 'switch', key: 'isAllDay', label: 'All day' },
      {
        kind: 'time',
        key: 'starts',
        label: 'Starts',
        isRequired: true,
        isShown: (visit) => !visit.isAllDay,
      },
    ];
    const onSubmit = vi.fn();
    function Sample() {
      const [draft, setDraft] = useState<Visit>({ isAllDay: true, starts: '' });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }
    renderUi(<Sample />);
    expect(screen.queryByText('Starts')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({ isAllDay: true, starts: '' });
  });

  describe('a many-choice field', () => {
    interface Thing {
      picks: readonly string[];
    }
    const options = [
      { value: 'loose', label: 'Loose one' },
      { value: 'fig', label: 'Fig', group: 'Kitchen' },
      { value: 'fern', label: 'Fern', group: 'Porch' },
      { value: 'basil', label: 'Basil', group: 'Kitchen' },
    ] as const;
    function Sample({
      start,
      isRequired = false,
      offered = options,
      onSubmit,
    }: {
      start: readonly string[];
      isRequired?: boolean;
      offered?: readonly { value: string; label: string; group?: string }[];
      onSubmit: (thing: Thing) => void;
    }) {
      const fields: readonly FormField<Thing>[] = [
        { kind: 'choices', key: 'picks', label: 'Which ones', isRequired, options: offered },
      ];
      const [draft, setDraft] = useState<Thing>({ picks: start });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }

    it('picks several of many choices, under their groups', async () => {
      const onSubmit = vi.fn();
      renderUi(<Sample start={[]} onSubmit={onSubmit} />);
      const kitchen = screen.getByRole('group', { name: 'Kitchen' });
      expect(
        within(kitchen)
          .getAllByRole('checkbox')
          .map((each) => each.textContent),
      ).toEqual(['Fig', 'Basil']);
      expect(screen.getByRole('group', { name: 'Porch' })).toHaveTextContent('Fern');
      await userEvent.click(screen.getByRole('checkbox', { name: 'Fern' }));
      await userEvent.click(screen.getByRole('checkbox', { name: 'Fig' }));
      expect(screen.getByRole('checkbox', { name: 'Fig' })).toHaveAttribute('aria-checked', 'true');
      await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      expect(onSubmit).toHaveBeenCalledWith({ picks: ['fig', 'fern'] });
    });

    it('asks for at least one when the field is required', async () => {
      const onSubmit = vi.fn();
      renderUi(<Sample start={[]} isRequired onSubmit={onSubmit} />);
      await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      expect(screen.getByText('Which ones is needed')).toBeVisible();
      expect(onSubmit).not.toHaveBeenCalled();
    });

    it('reaches every choice by keyboard', async () => {
      const onSubmit = vi.fn();
      renderUi(<Sample start={[]} onSubmit={onSubmit} />);
      for (const option of ['Loose one', 'Fig', 'Basil', 'Fern']) {
        await userEvent.tab();
        expect(screen.getByRole('checkbox', { name: option })).toHaveFocus();
        await userEvent.keyboard(' ');
        expect(screen.getByRole('checkbox', { name: option })).toHaveAttribute(
          'aria-checked',
          'true',
        );
      }
    });

    it('drops a value that is no longer offered', async () => {
      const onSubmit = vi.fn();
      renderUi(<Sample start={['gone', 'fig']} onSubmit={onSubmit} />);
      await userEvent.click(screen.getByRole('checkbox', { name: 'Fern' }));
      await userEvent.click(screen.getByRole('button', { name: 'Save' }));
      expect(onSubmit).toHaveBeenCalledWith({ picks: ['fig', 'fern'] });
    });

    it('says when there is nothing to choose from', () => {
      renderUi(<Sample start={[]} offered={[]} onSubmit={vi.fn()} />);
      expect(screen.getByText('Which ones')).toBeVisible();
      expect(screen.getByText('Nothing to choose from yet.')).toBeVisible();
    });
  });

  it('asks a field only while it applies, and does not check it otherwise', async () => {
    interface Tile {
      isLinked: boolean;
      count: number;
    }
    const fields: readonly FormField<Tile>[] = [
      { kind: 'switch', key: 'isLinked', label: 'Linked' },
      {
        kind: 'number',
        key: 'count',
        label: 'Count',
        min: 1,
        max: 5,
        isShown: (tile) => !tile.isLinked,
      },
    ];
    const onSubmit = vi.fn();
    function Sample() {
      // The count is out of range, which only matters while it is asked.
      const [draft, setDraft] = useState<Tile>({ isLinked: false, count: 9 });
      return <Form fields={fields} value={draft} onChange={setDraft} onSubmit={onSubmit} />;
    }
    renderUi(<Sample />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('switch', { name: 'Linked' }));
    expect(screen.queryByRole('textbox', { name: /Count/ })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledWith({ isLinked: true, count: 9 });
  });

  it('asks who with faces, and closes on a tap', async () => {
    const onPick = vi.fn();
    const onClose = vi.fn();
    renderUi(
      <WhoDialog
        opened
        title="Who did it?"
        people={[
          { id: 3, name: 'Fi', color: '#9be7b8' },
          { id: 4, name: 'Wren', color: '#cbb8ff' },
        ]}
        onPick={onPick}
        onClose={onClose}
      />,
    );
    expect(await screen.findByRole('dialog', { name: 'Who did it?' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: /Wren/ }));
    expect(onPick).toHaveBeenCalledWith(4);
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('folds a list away under its heading until it is asked for', async () => {
    renderUi(
      <Expander label="Calendars" count={2}>
        <p>Family</p>
      </Expander>,
    );
    const heading = screen.getByRole('button', { name: /Calendars\s*2/ });
    expect(heading).toHaveAttribute('aria-expanded', 'false');
    await userEvent.click(heading);
    expect(heading).toHaveAttribute('aria-expanded', 'true');
    await waitFor(() => {
      expect(screen.getByText('Family')).toBeVisible();
    });
  });

  it('draws a figure, and a mark of the same width when numbers are hidden', () => {
    renderUi(
      <>
        <Figure value="1,250" />
        <NumbersHiddenContext value={true}>
          <Figure>42%</Figure>
        </NumbersHiddenContext>
      </>,
    );
    expect(screen.getByText('1,250')).toBeVisible();
    expect(screen.queryByText('42%')).not.toBeInTheDocument();
    const mark = screen.getByRole('img', { name: 'Hidden' });
    expect(mark).toBeEmptyDOMElement();
    // As wide as the three characters it stands for.
    expect(mark.style.getPropertyValue('--figure-width')).toBe('3ch');
  });
});

describe('Form busy', () => {
  it.each([
    { isBusy: true, isEnabled: false },
    { isBusy: false, isEnabled: true },
  ])('has Save and Cancel enabled: $isEnabled when busy is $isBusy', ({ isBusy, isEnabled }) => {
    const canceled = vi.fn();
    renderUi(
      <Form
        fields={[{ kind: 'text', key: 'name', label: 'Name' }]}
        value={{ name: 'a' }}
        onChange={vi.fn()}
        onSubmit={vi.fn()}
        onCancel={canceled}
        isBusy={isBusy}
      />,
    );
    const cancel = screen.getByRole('button', { name: 'Cancel' });
    if (isEnabled) expect(cancel).toBeEnabled();
    else expect(cancel).toBeDisabled();
    if (isEnabled) expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
    else expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  });
});

describe('Form select', () => {
  it.each([
    { case: 'a plain choice', isSearchable: false },
    { case: 'a searchable choice', isSearchable: true },
  ])('draws $case with its description, off, and the error put on it', ({ isSearchable }) => {
    const options = [
      { value: 'a', label: 'Alex' },
      { value: 'j', label: 'Jo' },
    ];
    const fields: FormField<{ who: string }>[] = [
      {
        kind: 'select',
        key: 'who',
        label: 'Who files asks',
        description: 'Save the address and key first.',
        isDisabled: true,
        isSearchable,
        options,
      },
    ];
    renderUi(
      <Form
        fields={fields}
        value={{ who: '' }}
        onChange={vi.fn()}
        onSubmit={vi.fn()}
        fieldErrors={{ who: 'That user cannot file asks.' }}
      />,
    );
    expect(screen.getByRole('combobox', { name: 'Who files asks' })).toBeDisabled();
    expect(screen.getByText('Save the address and key first.')).toBeVisible();
    expect(screen.getByText('That user cannot file asks.')).toBeVisible();
  });
});

describe('Form submit', () => {
  const fields: FormField<{ name: string }>[] = [{ kind: 'text', key: 'name', label: 'Name' }];

  it.each([
    { name: 'a request that is still out', answer: () => new Promise<void>(() => undefined) },
    { name: 'a handler that sends nothing back', answer: () => undefined },
  ])('sends once for two fast presses of Save with $name', ({ answer }) => {
    const onSubmit = vi.fn(answer);
    renderUi(<Form fields={fields} value={{ name: 'x' }} onChange={vi.fn()} onSubmit={onSubmit} />);
    const save = screen.getByRole('button', { name: 'Save' });
    fireEvent.click(save);
    fireEvent.click(save);
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('lets Save send again after a request that was refused', async () => {
    const onSubmit = vi.fn(() => Promise.reject(new Error('refused')));
    renderUi(<Form fields={fields} value={{ name: 'x' }} onChange={vi.fn()} onSubmit={onSubmit} />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledTimes(2);
  });

  it('lets Save send again once the first request has settled', async () => {
    const onSubmit = vi.fn(() => Promise.resolve());
    renderUi(<Form fields={fields} value={{ name: 'x' }} onChange={vi.fn()} onSubmit={onSubmit} />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSubmit).toHaveBeenCalledTimes(2);
  });
});

describe('Dialog and the Form in it', () => {
  const fields: FormField<{ name: string }>[] = [{ kind: 'text', key: 'name', label: 'Name' }];
  const form = (
    <Form
      fields={fields}
      value={{ name: '' }}
      onChange={vi.fn()}
      onSubmit={vi.fn()}
      onCancel={vi.fn()}
    />
  );

  it.each([{ name: 'a short dialog' }, { name: 'a long one' }])(
    '$name caps its height and scrolls inside itself, with Save in view',
    ({ name }) => {
      const filler = name === 'a long one' ? Array.from({ length: 60 }, (_, index) => index) : [];
      renderUi(
        <Dialog opened onClose={vi.fn()} title="Edit">
          {filler.map((each) => (
            <p key={each}>Line {each}</p>
          ))}
          {form}
        </Dialog>,
      );
      const dialog = screen.getByRole('dialog', { name: 'Edit' });
      expect(dialog).toHaveStyle({ display: 'flex' });
      expect(dialog.querySelector('.mantine-Modal-body')).toHaveStyle({ display: 'flex' });
      const save = within(dialog).getByRole('button', { name: 'Save' });
      expect(save).toBeVisible();
      // The foot sits after the scrolling fields, not over them.
      expect(save.parentElement).not.toHaveStyle({ position: 'sticky' });
      const scroller = save.closest('form')?.firstElementChild;
      expect(scroller).toHaveStyle({ overflowY: 'auto' });
      expect(scroller).not.toContainElement(save);
    },
  );

  it('puts a refusal beside the foot, outside what scrolls, so it is in view', () => {
    renderUi(
      <Dialog opened onClose={vi.fn()} title="Edit">
        <Form
          fields={fields}
          value={{ name: '' }}
          onChange={vi.fn()}
          onSubmit={vi.fn()}
          onCancel={vi.fn()}
          error="Say how it is paced."
        />
      </Dialog>,
    );
    const alert = screen.getByRole('alert');
    const save = screen.getByRole('button', { name: 'Save' });
    const scroller = save.closest('form')?.firstElementChild;
    expect(alert).toHaveTextContent('Say how it is paced.');
    expect(scroller).not.toContainElement(alert);
  });

  it('keeps the foot in the page outside a dialog', () => {
    renderUi(form);
    expect(screen.getByRole('button', { name: 'Save' }).parentElement).not.toHaveStyle({
      position: 'sticky',
    });
  });
});

describe('Form people field', () => {
  interface Draft {
    owners: readonly number[];
    helpers: readonly number[];
  }
  const family = [
    { id: 1, name: 'Alex', color: '#9ec9ff' },
    { id: 2, name: 'Jo', color: '#ffb3d4' },
  ];
  const fields: FormField<Draft>[] = [
    {
      kind: 'people',
      key: 'owners',
      label: 'Whose',
      people: family,
      isRequired: true,
      takesFrom: 'helpers',
    },
    { kind: 'people', key: 'helpers', label: 'Helping', people: family, takesFrom: 'owners' },
  ];

  it.each([
    {
      name: 'a pick moves the person across',
      tap: ['Whose', 'Jo'],
      from: { owners: [1], helpers: [2] },
      to: { owners: [1, 2], helpers: [] },
    },
    {
      name: 'a pick of someone free keeps the other group',
      tap: ['Helping', 'Jo'],
      from: { owners: [1], helpers: [] },
      to: { owners: [1], helpers: [2] },
    },
  ])('$name', async ({ tap, from, to }) => {
    const onChange = vi.fn();
    renderUi(<Form fields={fields} value={from} onChange={onChange} onSubmit={vi.fn()} />);
    const [group = '', person = ''] = tap;
    await userEvent.click(
      within(screen.getByRole('group', { name: group })).getByRole('button', { name: person }),
    );
    expect(onChange).toHaveBeenCalledWith(to);
  });

  it('says a required group is needed and does not submit', async () => {
    const onSubmit = vi.fn();
    renderUi(
      <Form
        fields={fields}
        value={{ owners: [], helpers: [] }}
        onChange={vi.fn()}
        onSubmit={onSubmit}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Whose is needed')).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();
  });
});
