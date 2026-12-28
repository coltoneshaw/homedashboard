import { Group, Stack } from '@mantine/core';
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
  PersonAvatar,
  Text,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { AdminColumns } from './AdminColumns';
import { SectionHeader } from './SectionHeader';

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
  Sends a new row. Return the request's promise and the dialog stays open
  until it resolves; on a refusal it stays open with the values kept and the
  server's sentence in the form. Returning nothing closes it at once.
  */
  onAdd: (row: Row) => unknown;
  /**
  Sends a changed row, the same way as `onAdd`.
  */
  onSave: (row: Row) => unknown;
  /**
  Left out, a row cannot be removed here: a goal is closed, not deleted.
  */
  onRemove?: (id: string) => unknown;
  /**
  The word for taking a row away, "Remove" when left out.
  */
  removeWord?: string;
  /**
  Brings a row's answers back into line after each change in the form, when
  one answer limits another.
  */
  settle?: (row: Row) => Row;
  children?: ReactNode;
  /**
  Settings and small forms beside the list, in the narrow column (`AdminColumns`).
  */
  aside?: ReactNode;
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
  onAdd,
  onSave,
  onRemove,
  removeWord = 'Remove',
  settle,
  children,
  aside,
}: CrudAdminProperties<Row>) {
  const [draft, setDraft] = useState<Row>();
  const [removing, setRemoving] = useState<Row>();
  const [refusal, setRefusal] = useState<string>();
  const [isSending, setSending] = useState(false);

  const open = (row: Row | undefined) => {
    setRefusal(undefined);
    setDraft(row);
  };
  const close = () => {
    setRefusal(undefined);
    setDraft(undefined);
  };
  const isNew = draft?.id === '';
  const editing = rows.find((row) => row.id === draft?.id);

  const submit = async (row: Row) => {
    const sent: unknown = isNew ? onAdd(row) : onSave(row);
    if (!(sent instanceof Promise)) {
      close();
      return;
    }
    setRefusal(undefined);
    setSending(true);
    try {
      await sent;
      close();
    } catch (error: unknown) {
      setRefusal(error instanceof Error ? error.message : 'That did not save.');
    } finally {
      setSending(false);
    }
  };

  return (
    <Stack gap="md">
      <SectionHeader
        title={title}
        about={about}
        action={
          <Button
            leftSection={<Icon of={IconPlus} size="sm" />}
            onClick={() => {
              if (onStartAdd) onStartAdd();
              else open(blank);
            }}
          >
            {addLabel}
          </Button>
        }
      />

      <AdminColumns aside={aside}>
        <DataTable
          columns={columns}
          rows={rows}
          rowKey={(row) => row.id}
          minWidth={520}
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
                  label={`${removeWord} ${nameOf(row)}`}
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
      </AdminColumns>

      <Dialog
        opened={draft !== undefined}
        onClose={close}
        title={isNew || !editing ? addLabel : `Edit ${nameOf(editing)}`}
      >
        {draft && (
          <Form
            // A form opened on another row starts with nothing marked wrong.
            key={draft.id}
            fields={fields}
            value={draft}
            onChange={(row) => {
              setDraft(settle ? settle(row) : row);
            }}
            isBusy={isSending}
            error={refusal}
            onSubmit={submit}
            onCancel={close}
          />
        )}
      </Dialog>

      <ConfirmDialog
        opened={removing !== undefined}
        onClose={() => {
          setRemoving(undefined);
        }}
        title={removing ? `${removeWord} ${nameOf(removing)}?` : removeWord}
        confirmLabel={removeWord}
        onConfirm={() => {
          return removing ? onRemove?.(removing.id) : undefined;
        }}
      >
        This cannot be undone.
      </ConfirmDialog>
    </Stack>
  );
}

/**
A person in a table cell: their face and their name, or other words when there is nobody.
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
      <PersonAvatar name={person.name} color={person.color} size="sm" />
      <Text size="sm">{person.name}</Text>
    </Group>
  );
}
