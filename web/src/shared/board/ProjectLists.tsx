import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { Project, ProjectList } from '@/lib/wire';
import { Button, Callout, ConfirmDialog, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { withListTile, withoutListTile } from './projectTiles';
import {
  useAddProjectList,
  useBringBackProjectList,
  usePutAwayProjectList,
  useRenameProjectList,
} from './useBoardTemplates';
import { useSaveBoard, useSavedBoard } from './useSavedBoard';

interface Naming {
  name: string;
}

interface NewList extends Naming {
  usesPrice: boolean;
}

const nameFields: readonly FormField<Naming>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 60 },
];

const newListFields: readonly FormField<NewList>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 60 },
  { kind: 'switch', key: 'usesPrice', label: 'Prices' },
];

/**
Keeps a project's board in step with its lists: a new list gets a tile at the
end, and a list put away takes its tile with it.
*/
function useBoardTiles(boardKey: string) {
  const board = useSavedBoard(boardKey).data;
  const save = useSaveBoard(boardKey);
  return (items: (current: NonNullable<typeof board>['items']) => typeof current) => {
    if (board === undefined) return;
    save.mutate({
      items: items(board.items),
      ...(board.grid && { grid: board.grid }),
      ...(board.schedule && { schedule: board.schedule }),
    });
  };
}

/**
Add a list: its name and whether its rows take a price, then a tile for it on
the project's board.
*/
export function AddListDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const add = useAddProjectList();
  const place = useBoardTiles(project.boardKey);
  const [draft, setDraft] = useState<NewList>({ name: '', usesPrice: false });
  const [wasOpen, setWasOpen] = useState(opened);
  if (wasOpen !== opened) {
    setWasOpen(opened);
    setDraft({ name: '', usesPrice: false });
    add.reset();
  }
  return (
    <Dialog opened={opened} onClose={onClose} title="Add a list">
      <Form
        fields={newListFields}
        value={draft}
        onChange={setDraft}
        submitLabel="Add list"
        onCancel={onClose}
        isBusy={add.isPending}
        error={add.error?.message}
        onSubmit={(done) => {
          add.mutate(
            { id: project.id, name: done.name.trim(), usesPrice: done.usesPrice },
            {
              onSuccess: (list) => {
                place((items) => withListTile(items, list.listId));
                onClose();
              },
            },
          );
        }}
      />
    </Dialog>
  );
}

/**
A project's lists beyond its tasks list, each renamed or put away here, and
the ones put away, each reopened with its tile. The tasks list is renamed with
the project and never put away.
*/
export function ListsDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const rename = useRenameProjectList();
  const putAway = usePutAwayProjectList();
  const bringBack = useBringBackProjectList();
  const tiles = useBoardTiles(project.boardKey);
  const [renaming, setRenaming] = useState<ProjectList | undefined>();
  const [leaving, setLeaving] = useState<ProjectList | undefined>();
  const [draft, setDraft] = useState<Naming>({ name: '' });
  const lists = project.lists.filter((list) => !list.isTasks);
  const away = project.putAwayLists ?? [];
  return (
    <>
      <Dialog
        opened={opened && leaving === undefined}
        onClose={() => {
          setRenaming(undefined);
          onClose();
        }}
        title={renaming ? `Rename ${renaming.name}` : 'Lists'}
      >
        {renaming ? (
          <Form
            fields={nameFields}
            value={draft}
            onChange={setDraft}
            submitLabel="Rename"
            onCancel={() => {
              setRenaming(undefined);
            }}
            isBusy={rename.isPending}
            error={rename.error?.message}
            onSubmit={(done) => {
              rename.mutate(
                { id: project.id, listId: renaming.listId, name: done.name.trim() },
                {
                  onSuccess: () => {
                    setRenaming(undefined);
                  },
                },
              );
            }}
          />
        ) : (
          <Stack gap="sm">
            {lists.map((list) => (
              <Group key={list.listId} justify="space-between" wrap="nowrap">
                <Text size="lg">{list.name}</Text>
                <Group gap="xs" wrap="nowrap">
                  <Button
                    kind="quiet"
                    onClick={() => {
                      setDraft({ name: list.name });
                      rename.reset();
                      setRenaming(list);
                    }}
                  >
                    Rename
                  </Button>
                  <Button
                    kind="quiet"
                    onClick={() => {
                      putAway.reset();
                      setLeaving(list);
                    }}
                  >
                    Put away
                  </Button>
                </Group>
              </Group>
            ))}
            {away.length > 0 && (
              <Text tone="quiet" kind="label">
                Put away
              </Text>
            )}
            {away.map((list) => (
              <Group key={list.listId} justify="space-between" wrap="nowrap">
                <Text size="lg">{list.name}</Text>
                <Button
                  kind="quiet"
                  loading={bringBack.isPending && bringBack.variables.listId === list.listId}
                  onClick={() => {
                    bringBack.mutate(
                      { id: project.id, listId: list.listId },
                      {
                        onSuccess: () => {
                          tiles((items) => withListTile(items, list.listId));
                        },
                      },
                    );
                  }}
                >
                  Reopen
                </Button>
              </Group>
            ))}
            {bringBack.error && <Callout kind="error" title={bringBack.error.message} />}
          </Stack>
        )}
      </Dialog>
      <ConfirmDialog
        opened={leaving !== undefined}
        title={`Put away ${leaving?.name ?? ''}?`}
        kind="primary"
        confirmLabel="Put away"
        cancelLabel="Cancel"
        onClose={() => {
          setLeaving(undefined);
        }}
        onConfirm={async () => {
          if (leaving === undefined) return;
          await putAway.mutateAsync({ id: project.id, listId: leaving.listId });
          tiles((items) => withoutListTile(items, leaving.listId));
          setLeaving(undefined);
        }}
      >
        Its tile leaves the board. Reopen it from Lists.
      </ConfirmDialog>
    </>
  );
}
