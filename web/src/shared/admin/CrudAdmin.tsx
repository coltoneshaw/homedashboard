import { ColorSwatch, Group, Stack } from '@mantine/core';
import { IconPencil, IconPlus, IconTrash } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import {
  Button,
  ConfirmDialog,
  DataTable,
  Dialog,
  Form,
  Icon,
  IconButton,
  Text,
  Title,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';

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
  fields: readonly FormField<Row>[];
  /**
  What a row is called in "Edit ..." and "Remove ...".
  */
  nameOf: (row: Row) => string;
  /**
  Extra buttons for a row, before edit and remove.
  */
  rowActions?: (row: Row) => ReactNode;
  /**
  Left out, the add button opens the form. Given, it is called instead and the
  section draws its own way to add.
  */
  onStartAdd?: () => void;
  /**
  On a narrow screen each row becomes a card with its buttons along the bottom, so they never scroll out of reach.
  */
  isStacking?: boolean;
  onAdd: (row: Row) => void;
  onSave: (row: Row) => void;
  /**
  Left out, a row cannot be removed here: a goal is closed, not deleted.
  */
  onRemove?: (id: string) => void;
  /**
  Narrow screens show each row as a card, so its buttons stay in reach.
  */
  isStacking?: boolean;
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
  onStartAdd,
  isStacking = false,
  onAdd,
  onSave,
  onRemove,
  isStacking = false,
  children,
}: CrudAdminProperties<Row>) {
  const [draft, setDraft] = useState<Row>();
  const [removing, setRemoving] = useState<Row>();

  const open = setDraft;
  const isNew = draft?.id === '';
  const editing = rows.find((row) => row.id === draft?.id);

  return (
    <Stack gap="md">
      <Group justify="space-between" align="flex-start">
        <Stack gap={0}>
          <Title order={2}>{title}</Title>
          <Text tone="quiet">{about}</Text>
        </Stack>
        <Button
          leftSection={<Icon of={IconPlus} size="sm" />}
          onClick={() => {
            if (onStartAdd) onStartAdd();
            else open(blank);
          }}
        >
          {addLabel}
        </Button>
      </Group>

      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(row) => row.id}
        minWidth={520}
        isStacking={isStacking}
        empty="Nothing here yet."
        isHoverable
        actions={(row) => (
          <>
            {rowActions?.(row)}
            <IconButton
              kind="soft"
              label={`Edit ${nameOf(row)}`}
              onClick={() => {
                open(row);
              }}
              icon={IconPencil}
            />
            {onRemove && (
              <IconButton
                kind="soft-danger"
                label={`Remove ${nameOf(row)}`}
                onClick={() => {
                  setRemoving(row);
                }}
                icon={IconTrash}
              />
            )}
          </>
        )}
      />

      {children}

      <Dialog
        opened={draft !== undefined}
        onClose={() => {
          setDraft(undefined);
        }}
        title={isNew || !editing ? addLabel : `Edit ${nameOf(editing)}`}
      >
        {draft && (
          <Form
            // A form opened on another row starts with nothing marked wrong.
            key={draft.id}
            fields={fields}
            value={draft}
            onChange={setDraft}
            onSubmit={(row) => {
              if (isNew) onAdd(row);
              else onSave(row);
              setDraft(undefined);
            }}
            onCancel={() => {
              setDraft(undefined);
            }}
          />
        )}
      </Dialog>

      <ConfirmDialog
        opened={removing !== undefined}
        onClose={() => {
          setRemoving(undefined);
        }}
        title={removing ? `Remove ${nameOf(removing)}?` : 'Remove'}
        confirmLabel="Remove"
        onConfirm={() => {
          if (removing) onRemove?.(removing.id);
        }}
      >
        This cannot be undone.
      </ConfirmDialog>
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
