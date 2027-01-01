import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { Project } from '@/lib/wire';
import { Button, Callout, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { goalLink, withLinkedTile, withoutLinkedTile } from './projectTiles';
import { useRegistry } from './registry';
import { useLinkProjectGoal, useUnlinkProjectGoal } from './useBoardTemplates';
import { useBoardTiles } from './useBoardTiles';
import { useGoalChoices } from './useGoalChoices';

/**
The most goals one project links, as the server holds it.
*/
const MOST = 6;

interface Choosing {
  seriesId: string;
}

/**
Link a goal: the goals the project links, each unlinked here, and one more
chosen from the goals still going. Each link puts the goal's tile on the
project's board and each unlink takes it off.
*/
export function GoalsDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const registry = useRegistry();
  const choices = useGoalChoices().data ?? [];
  const link = useLinkProjectGoal();
  const unlink = useUnlinkProjectGoal();
  const tiles = useBoardTiles(project.boardKey);
  const [draft, setDraft] = useState<Choosing>({ seriesId: '' });
  const [wasOpen, setWasOpen] = useState(opened);
  if (wasOpen !== opened) {
    setWasOpen(opened);
    setDraft({ seriesId: '' });
    link.reset();
    unlink.reset();
  }
  const sizesOf = (widget: string) => registry.widget(widget)?.sizes ?? [];
  const linkedIds = new Set((project.goals ?? []).map((goal) => goal.seriesId));
  const linked = choices.filter((goal) => linkedIds.has(goal.seriesId));
  const open = choices.filter((goal) => goal.state === 'active' && !linkedIds.has(goal.seriesId));
  // The first goal is chosen until another is, and again when the chosen one is linked.
  const value = open.some((goal) => String(goal.seriesId) === draft.seriesId)
    ? draft
    : { seriesId: String(open[0]?.seriesId ?? '') };
  const fields: readonly FormField<Choosing>[] = [
    {
      kind: 'select',
      key: 'seriesId',
      label: 'Goal',
      options: open.map((goal) => ({ value: String(goal.seriesId), label: goal.title })),
    },
  ];
  return (
    <Dialog opened={opened} onClose={onClose} title="Link a goal">
      <Stack gap="md">
        {linked.map((goal) => (
          <Group key={goal.seriesId} justify="space-between" wrap="nowrap">
            <Text size="lg">{goal.title}</Text>
            <Button
              kind="quiet"
              loading={unlink.isPending && unlink.variables.seriesId === goal.seriesId}
              onClick={() => {
                unlink.mutate(
                  { id: project.id, seriesId: goal.seriesId },
                  {
                    onSuccess: () => {
                      tiles.change((items, grid) =>
                        withoutLinkedTile(items, goalLink(goal.seriesId).id, sizesOf, grid),
                      );
                    },
                  },
                );
              }}
            >
              Unlink
            </Button>
          </Group>
        ))}
        {unlink.error && <Callout kind="error" title={unlink.error.message} />}
        {tiles.problem}
        {linkedIds.size >= MOST || open.length === 0 ? (
          <Group justify="space-between" wrap="nowrap">
            <Text tone="quiet">
              {linkedIds.size >= MOST ? `${String(MOST)} goals linked` : 'No goals to link'}
            </Text>
            <Button kind="quiet" onClick={onClose}>
              Close
            </Button>
          </Group>
        ) : (
          <Form
            fields={fields}
            value={value}
            onChange={setDraft}
            submitLabel="Link"
            onCancel={onClose}
            isBusy={link.isPending}
            error={link.error?.message}
            onSubmit={(done) => {
              const seriesId = Number(done.seriesId);
              link.mutate(
                { id: project.id, seriesId },
                {
                  onSuccess: () => {
                    tiles.change((items, grid) =>
                      withLinkedTile(items, goalLink(seriesId), sizesOf, grid),
                    );
                  },
                },
              );
            }}
          />
        )}
      </Stack>
    </Dialog>
  );
}
