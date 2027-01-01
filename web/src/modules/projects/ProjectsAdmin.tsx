import { Stack } from '@mantine/core';
import { useState } from 'react';
import { weekdayShortDay } from '@/lib/dates';
import type { Project, ProjectTemplate } from '@/lib/wire';
import { SectionHeader } from '@/shared/admin';
import {
  useBoardTemplates,
  useProjects,
  useProjectState,
  useRemoveTemplate,
  useRenameTemplate,
} from '@/shared/board';
import { Button, ConfirmDialog, DataTable, Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';

/**
Admin, Projects: the projects put away, each with Reopen, and a parent's own
templates, each with Rename and Remove. A template is changed by starting a
project from it and saving that again.
*/
export function ProjectsAdmin() {
  const projects = useProjects();
  const templates = useBoardTemplates();
  return (
    <Stack gap="xl">
      <Stack gap="md">
        <SectionHeader title="Put away" />
        <QueryState query={projects} errorTitle="Could not load the projects">
          {(list) => <PutAway list={list.filter((each) => each.state === 'over')} />}
        </QueryState>
      </Stack>
      <Stack gap="md">
        <SectionHeader title="Your templates" />
        <QueryState query={templates} errorTitle="Could not load the templates">
          {(list) => <Saved list={list.filter((each) => each.isSaved)} />}
        </QueryState>
      </Stack>
    </Stack>
  );
}

function PutAway({ list }: { list: readonly Project[] }) {
  const state = useProjectState();
  return (
    <DataTable
      rows={list}
      rowKey={(row) => row.id}
      minWidth={420}
      empty="Nothing put away."
      columns={[
        { header: 'Project', cell: (row) => row.name, isRowHeader: true },
        { header: 'Day', cell: (row) => (row.day ? weekdayShortDay(row.day) : 'No day') },
      ]}
      actions={(row) => (
        <Button
          kind="soft"
          loading={state.isPending && state.variables.id === row.id}
          onClick={() => {
            state.mutate({ id: row.id, isGoing: true });
          }}
        >
          Reopen
        </Button>
      )}
    />
  );
}

interface Naming {
  name: string;
}

const namingFields: readonly FormField<Naming>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 60 },
];

function Saved({ list }: { list: readonly ProjectTemplate[] }) {
  const rename = useRenameTemplate();
  const remove = useRemoveTemplate();
  const [renaming, setRenaming] = useState<ProjectTemplate | undefined>();
  const [removing, setRemoving] = useState<ProjectTemplate | undefined>();
  const [draft, setDraft] = useState<Naming>({ name: '' });
  return (
    <>
      <DataTable
        rows={list}
        rowKey={(row) => row.id}
        minWidth={420}
        empty="No templates of your own yet."
        columns={[
          { header: 'Template', cell: (row) => row.name, isRowHeader: true },
          { header: 'Steps', cell: (row) => row.rows },
        ]}
        actions={(row) => (
          <>
            <Button
              kind="soft"
              onClick={() => {
                setDraft({ name: row.name });
                rename.reset();
                setRenaming(row);
              }}
            >
              Rename
            </Button>
            <Button
              kind="soft-danger"
              onClick={() => {
                setRemoving(row);
              }}
            >
              Remove
            </Button>
          </>
        )}
      />
      <Dialog
        opened={renaming !== undefined}
        onClose={() => {
          setRenaming(undefined);
        }}
        title="Rename"
      >
        <Form
          fields={namingFields}
          value={draft}
          onChange={setDraft}
          submitLabel="Rename"
          onCancel={() => {
            setRenaming(undefined);
          }}
          isBusy={rename.isPending}
          error={rename.error?.message}
          onSubmit={async (done) => {
            if (!renaming) return;
            await rename.mutateAsync({ id: renaming.id, name: done.name.trim() });
            setRenaming(undefined);
          }}
        />
      </Dialog>
      <ConfirmDialog
        opened={removing !== undefined}
        title={`Remove ${removing?.name ?? ''}?`}
        confirmLabel="Remove"
        cancelLabel="Keep it"
        onClose={() => {
          setRemoving(undefined);
        }}
        onConfirm={async () => {
          if (removing) await remove.mutateAsync(removing.id);
        }}
      >
        Projects made from it keep going.
      </ConfirmDialog>
    </>
  );
}
