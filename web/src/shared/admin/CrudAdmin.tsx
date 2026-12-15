import {
  ActionIcon,
  ColorInput,
  ColorSwatch,
  Group,
  Modal,
  NativeSelect,
  NumberInput,
  PasswordInput,
  Stack,
  Switch,
  Table,
  Textarea,
  TextInput,
} from '@mantine/core';
import { IconPencil, IconPlus, IconTrash } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode, SyntheticEvent } from 'react';
import { Button, Text, Title } from '@/shared/ds';

type KeysOf<Row, Value> = {
  [Key in keyof Row]-?: Row[Key] extends Value ? Key : never;
}[keyof Row] &
  string;

interface WordsField<Row> {
  kind: 'text' | 'textarea' | 'secret' | 'color';
  key: KeysOf<Row, string>;
  label: string;
  description?: string;
  isRequired?: boolean;
  /**
  What a filled-in value has to look like, and what to say when it does not.
  */
  pattern?: RegExp;
  patternError?: string;
  swatches?: readonly string[];
}

interface ChoiceField<Row> {
  kind: 'select';
  key: KeysOf<Row, string>;
  label: string;
  options: readonly (string | { value: string; label: string })[];
}

interface NumberField<Row> {
  kind: 'number';
  key: KeysOf<Row, number>;
  label: string;
  min: number;
  max: number;
}

interface SwitchField<Row> {
  kind: 'switch';
  key: KeysOf<Row, boolean>;
  label: string;
  description?: string;
}

/**
One input of a section's add and edit form.
*/
export type AdminField<Row> =
  | WordsField<Row>
  | ChoiceField<Row>
  | NumberField<Row>
  | SwitchField<Row>;

function problemWith<Row>(field: AdminField<Row>, value: unknown): string | undefined {
  switch (field.kind) {
    case 'text':
    case 'textarea':
    case 'secret':
    case 'color': {
      const words = typeof value === 'string' ? value.trim() : '';
      if (words === '') return field.isRequired ? `${field.label} is needed` : undefined;
      if (field.pattern && !field.pattern.test(words)) return field.patternError ?? 'Check this';
      return undefined;
    }
    case 'number': {
      const isInRange = typeof value === 'number' && value >= field.min && value <= field.max;
      return isInRange ? undefined : `A whole number from ${field.min} to ${field.max}`;
    }
    case 'select':
    case 'switch': {
      return undefined;
    }
  }
}

interface FieldInputProperties<Row> {
  field: AdminField<Row>;
  draft: Row;
  error: string | undefined;
  onChange: (next: Row) => void;
}

function FieldInput<Row>({ field, draft, error, onChange }: FieldInputProperties<Row>) {
  const value: unknown = draft[field.key];
  const words = typeof value === 'string' ? value : '';
  const write = (next: string | number | boolean) => {
    onChange({ ...draft, [field.key]: next });
  };
  switch (field.kind) {
    case 'text': {
      return (
        <TextInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'textarea': {
      return (
        <Textarea
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          autosize
          minRows={2}
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'secret': {
      return (
        <PasswordInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          inputMode="numeric"
          autoComplete="off"
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'color': {
      return (
        <ColorInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          format="hex"
          swatches={[...(field.swatches ?? [])]}
          value={words}
          error={error}
          onChange={write}
        />
      );
    }
    case 'select': {
      return (
        <NativeSelect
          label={field.label}
          data={[...field.options]}
          value={words}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'number': {
      return (
        <NumberInput
          label={field.label}
          required
          allowDecimal={false}
          min={field.min}
          max={field.max}
          value={typeof value === 'number' && !Number.isNaN(value) ? value : ''}
          error={error}
          onChange={(next) => {
            write(typeof next === 'number' ? next : NaN);
          }}
        />
      );
    }
    case 'switch': {
      return (
        <Switch
          label={field.label}
          description={field.description}
          checked={value === true}
          onChange={(event) => {
            write(event.currentTarget.checked);
          }}
        />
      );
    }
  }
}

interface CrudAdminProperties<Row extends { id: string }> {
  title: string;
  /**
  One line under the title saying what the list is for.
  */
  about: string;
  /**
  The words on the add button and the add form, "Add a person".
  */
  addLabel: string;
  rows: readonly Row[];
  /**
  What the add form starts with. Its id is empty; the section gives the real one.
  */
  blank: Row;
  columns: readonly { header: string; cell: (row: Row) => ReactNode }[];
  fields: readonly AdminField<Row>[];
  /**
  What a row is called in "Edit ..." and "Remove ...".
  */
  nameOf: (row: Row) => string;
  /**
  Extra buttons for a row, before edit and remove.
  */
  rowActions?: (row: Row) => ReactNode;
  onAdd: (row: Row) => void;
  onSave: (row: Row) => void;
  onRemove: (id: string) => void;
  children?: ReactNode;
}

/**
An Admin section: a table of what exists, an add and edit form in a dialog
that checks what was typed, and remove with a confirm.
*/
export function CrudAdmin<Row extends { id: string }>({
  title,
  about,
  addLabel,
  rows,
  blank,
  columns,
  fields,
  nameOf,
  rowActions,
  onAdd,
  onSave,
  onRemove,
  children,
}: CrudAdminProperties<Row>) {
  const [draft, setDraft] = useState<Row>();
  const [hasTried, setHasTried] = useState(false);
  const [removing, setRemoving] = useState<Row>();

  const open = (row: Row) => {
    setHasTried(false);
    setDraft(row);
  };
  const problems =
    draft === undefined ? [] : fields.map((field) => problemWith(field, draft[field.key]));
  const isNew = draft?.id === '';
  const editing = rows.find((row) => row.id === draft?.id);

  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    if (draft === undefined) return;
    if (problems.some((problem) => problem !== undefined)) {
      setHasTried(true);
      return;
    }
    if (isNew) onAdd(draft);
    else onSave(draft);
    setDraft(undefined);
  };

  return (
    <Stack gap="md">
      <Group justify="space-between" align="flex-start">
        <Stack gap={0}>
          <Title order={2}>{title}</Title>
          <Text tone="quiet">{about}</Text>
        </Stack>
        <Button
          leftSection={<IconPlus size={16} />}
          onClick={() => {
            open(blank);
          }}
        >
          {addLabel}
        </Button>
      </Group>

      <Table.ScrollContainer minWidth={520}>
        <Table verticalSpacing="sm" striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              {columns.map((column) => (
                <Table.Th key={column.header}>{column.header}</Table.Th>
              ))}
              <Table.Th aria-label="Actions" />
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.length === 0 && (
              <Table.Tr>
                <Table.Td colSpan={columns.length + 1}>
                  <Text tone="quiet">Nothing here yet.</Text>
                </Table.Td>
              </Table.Tr>
            )}
            {rows.map((row) => (
              <Table.Tr key={row.id}>
                {columns.map((column) => (
                  <Table.Td key={column.header}>{column.cell(row)}</Table.Td>
                ))}
                <Table.Td>
                  <Group gap="xs" justify="flex-end" wrap="nowrap">
                    {rowActions?.(row)}
                    <ActionIcon
                      variant="subtle"
                      aria-label={`Edit ${nameOf(row)}`}
                      onClick={() => {
                        open(row);
                      }}
                    >
                      <IconPencil size={18} />
                    </ActionIcon>
                    <ActionIcon
                      variant="subtle"
                      color="red"
                      aria-label={`Remove ${nameOf(row)}`}
                      onClick={() => {
                        setRemoving(row);
                      }}
                    >
                      <IconTrash size={18} />
                    </ActionIcon>
                  </Group>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>

      {children}

      <Modal
        opened={draft !== undefined}
        onClose={() => {
          setDraft(undefined);
        }}
        title={isNew || !editing ? addLabel : `Edit ${nameOf(editing)}`}
      >
        {draft && (
          <form noValidate onSubmit={submit}>
            <Stack gap="md">
              {fields.map((field, index) => (
                <FieldInput
                  key={field.key}
                  field={field}
                  draft={draft}
                  error={hasTried ? problems[index] : undefined}
                  onChange={setDraft}
                />
              ))}
              <Group justify="flex-end">
                <Button
                  kind="quiet"
                  onClick={() => {
                    setDraft(undefined);
                  }}
                >
                  Cancel
                </Button>
                <Button type="submit">Save</Button>
              </Group>
            </Stack>
          </form>
        )}
      </Modal>

      <Modal
        opened={removing !== undefined}
        onClose={() => {
          setRemoving(undefined);
        }}
        title={removing ? `Remove ${nameOf(removing)}?` : 'Remove'}
      >
        <Stack gap="md">
          <Text>This cannot be undone.</Text>
          <Group justify="flex-end">
            <Button
              kind="quiet"
              onClick={() => {
                setRemoving(undefined);
              }}
            >
              Keep it
            </Button>
            <Button
              kind="danger"
              onClick={() => {
                if (removing) onRemove(removing.id);
                setRemoving(undefined);
              }}
            >
              Remove
            </Button>
          </Group>
        </Stack>
      </Modal>
    </Stack>
  );
}

/**
A person in a table cell: their colour and their name, or other words when there is nobody.
*/
export function PersonCell({
  person,
  nobody,
}: {
  person: { name: string; color: string } | undefined;
  nobody: string;
}) {
  if (!person)
    return (
      <Text size="sm" tone="quiet">
        {nobody}
      </Text>
    );
  return (
    <Group gap="xs" wrap="nowrap">
      <ColorSwatch color={person.color} size={16} />
      <Text size="sm">{person.name}</Text>
    </Group>
  );
}
