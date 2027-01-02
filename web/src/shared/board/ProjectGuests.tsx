import { Group, Stack, TextInput } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { useState } from 'react';
import type { Project, ProjectGuest } from '@/lib/wire';
import { Button, Callout, Dialog, Icon, PersonAvatar, Text } from '@/shared/ds';
import { comingLink, withLinkedTile } from './projectTiles';
import { useRegistry } from './registry';
import { useBoardTiles } from './useBoardTiles';
import { useAddGuest, useGuestChoices, useRemoveGuest } from './useProjectGuests';

/**
More people than this and the dialog has a search field above the list.
*/
const MOST_WITHOUT_SEARCH = 8;

/**
Everyone coming, as neutral initials and names, for a reader who may not
change it.
*/
export function GuestsList({ guests }: { guests: readonly ProjectGuest[] }) {
  return (
    <Stack gap="sm">
      {guests.map((guest) => (
        <Group key={guest.contactId} gap="sm" wrap="nowrap">
          <PersonAvatar name={guest.name} size="lg" />
          <Text size="xl">{guest.name}</Text>
        </Group>
      ))}
    </Stack>
  );
}

/**
Guests: the people from People who are coming to the project. A row is
ticked to add and tapped again to remove. A guest is only coming, never given
a task.
*/
export function GuestsDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const choices = useGuestChoices().data ?? [];
  const add = useAddGuest();
  const remove = useRemoveGuest();
  const registry = useRegistry();
  const tiles = useBoardTiles(project.boardKey);
  const sizesOf = (widget: string) => registry.widget(widget)?.sizes ?? [];
  const [search, setSearch] = useState('');
  const [wasOpen, setWasOpen] = useState(opened);
  if (wasOpen !== opened) {
    setWasOpen(opened);
    setSearch('');
    add.reset();
    remove.reset();
  }
  const coming = new Set((project.guests ?? []).map((guest) => guest.contactId));
  const words = search.trim().toLowerCase();
  const shown = choices.filter((choice) => choice.name.toLowerCase().includes(words));
  const error = add.error ?? remove.error;
  return (
    <Dialog opened={opened} onClose={onClose} title="Guests">
      <Stack gap="md">
        {choices.length > MOST_WITHOUT_SEARCH && (
          <TextInput
            aria-label="Search people"
            placeholder="Search people"
            value={search}
            onChange={(event) => {
              setSearch(event.currentTarget.value);
            }}
          />
        )}
        {choices.length === 0 ? (
          <Text tone="quiet">No people to add</Text>
        ) : (
          <Stack gap="xs">
            {shown.map((choice) => {
              const isComing = coming.has(choice.id);
              return (
                <Button
                  key={choice.id}
                  kind={isComing ? 'soft' : 'quiet'}
                  size="lg"
                  justify="flex-start"
                  fullWidth
                  aria-pressed={isComing}
                  leftSection={<PersonAvatar name={choice.name} size="sm" />}
                  onClick={() => {
                    if (isComing) remove.mutate({ id: project.id, contactId: choice.id });
                    else {
                      add.mutate(
                        { id: project.id, contactId: choice.id },
                        {
                          onSuccess: () => {
                            tiles.change((items, grid) =>
                              withLinkedTile(items, comingLink(project.boardKey), sizesOf, grid),
                            );
                          },
                        },
                      );
                    }
                  }}
                >
                  {choice.name}
                  {isComing && <Icon of={IconCheck} tone="active" />}
                </Button>
              );
            })}
          </Stack>
        )}
        {tiles.problem}
        {error && <Callout kind="error" title={error.message} />}
        <Group justify="flex-end">
          <Button kind="quiet" onClick={onClose}>
            Close
          </Button>
        </Group>
      </Stack>
    </Dialog>
  );
}
