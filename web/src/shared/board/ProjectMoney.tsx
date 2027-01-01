import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { Project } from '@/lib/wire';
import { Button, Callout, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { budgetLink, withLinkedTile, withoutLinkedTile } from './projectTiles';
import { useRegistry } from './registry';
import { useLinkProjectMoney, useUnlinkProjectMoney } from './useBoardTemplates';
import { useBoardTiles } from './useBoardTiles';
import { useBudgetChoices } from './useBudgetChoices';

interface Choosing {
  ref: string;
}

/**
Link a budget: the one budget category the project links, unlinked here, or a
category chosen to link. The link puts the category's tile on the project's
board and the unlink takes it off.
*/
export function MoneyDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const registry = useRegistry();
  const choices = useBudgetChoices().data ?? [];
  const link = useLinkProjectMoney();
  const unlink = useUnlinkProjectMoney();
  const tiles = useBoardTiles(project.boardKey);
  const [draft, setDraft] = useState<Choosing>({ ref: '' });
  const [wasOpen, setWasOpen] = useState(opened);
  if (wasOpen !== opened) {
    setWasOpen(opened);
    setDraft({ ref: '' });
    link.reset();
    unlink.reset();
  }
  const sizesOf = (widget: string) => registry.widget(widget)?.sizes ?? [];
  const linked = project.money;
  const linkedName = choices.find((choice) => choice.ref === linked?.ref)?.name;
  // The first category is chosen until another is.
  const value = choices.some((choice) => choice.ref === draft.ref)
    ? draft
    : { ref: choices[0]?.ref ?? '' };
  const fields: readonly FormField<Choosing>[] = [
    {
      kind: 'select',
      key: 'ref',
      label: 'Budget',
      options: choices.map((choice) => ({ value: choice.ref, label: choice.name })),
    },
  ];
  const close = (
    <Group justify="flex-end">
      <Button kind="quiet" onClick={onClose}>
        Close
      </Button>
    </Group>
  );
  let body: ReactNode;
  if (linked !== undefined) {
    body = (
      <>
        <Group justify="space-between" wrap="nowrap">
          <Text size="lg">
            {linked.isGone === true ? 'No longer in Money' : (linkedName ?? linked.ref)}
          </Text>
          <Button
            kind="quiet"
            loading={unlink.isPending}
            onClick={() => {
              unlink.mutate(
                { id: project.id, ref: linked.ref },
                {
                  onSuccess: () => {
                    tiles.change((items, grid) =>
                      withoutLinkedTile(items, budgetLink(linked.ref).id, sizesOf, grid),
                    );
                  },
                },
              );
            }}
          >
            {linked.isGone === true ? 'Clear' : 'Unlink'}
          </Button>
        </Group>
        {unlink.error && <Callout kind="error" title={unlink.error.message} />}
        {close}
      </>
    );
  } else if (choices.length > 0) {
    body = (
      <Form
        fields={fields}
        value={value}
        onChange={setDraft}
        submitLabel="Link"
        onCancel={onClose}
        isBusy={link.isPending}
        error={link.error?.message}
        onSubmit={(done) => {
          link.mutate(
            { id: project.id, ref: done.ref },
            {
              onSuccess: () => {
                tiles.change((items, grid) =>
                  withLinkedTile(items, budgetLink(done.ref), sizesOf, grid),
                );
              },
            },
          );
        }}
      />
    );
  } else {
    body = (
      <Group justify="space-between" wrap="nowrap">
        <Text tone="quiet">No budgets to link</Text>
        <Button kind="quiet" onClick={onClose}>
          Close
        </Button>
      </Group>
    );
  }
  return (
    <Dialog opened={opened} onClose={onClose} title="Link a budget">
      <Stack gap="md">
        {body}
        {tiles.problem}
      </Stack>
    </Dialog>
  );
}
