import { Group, Stack, TextInput } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { useState } from 'react';
import type { Project } from '@/lib/wire';
import { Button, Callout, Dialog, Icon, PersonAvatar, Text } from '@/shared/ds';
import { useAddGuest, useGuestChoices, useRemoveGuest } from './useProjectGuests';

/**
More people than this and the dialog has a search field above the list.
*/
const MOST_WITHOUT_SEARCH = 8;

/**
The most guests the Coming row names; the rest are "+N more".
*/
const MOST_NAMED = 6;

/**
Who is coming: a row of the guests as neutral initials and names, for anyone
who may see the project. Nothing when there are none.
*/
export function ProjectComing({ project }: { project: Project }) {
  const guests = project.guests ?? [];
  if (guests.length === 0) return null;
  const named = guests.slice(0, MOST_NAMED);
  return (
    <Group gap="lg" align="center" aria-label="Coming" px="md" py="sm">
      <Text tone="quiet" size="xl">
        Coming
      </Text>
      {named.map((guest) => (
        <Group key={guest.contactId} gap="xs" wrap="nowrap">
          <PersonAvatar name={guest.name} size="lg" />
          <Text size="xl">{guest.name}</Text>
        </Group>
      ))}
      {guests.length > named.length && (
        <Text tone="quiet" size="xl">
          +{guests.length - named.length} more
        </Text>
      )}
    </Group>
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
                    else add.mutate({ id: project.id, contactId: choice.id });
                  }}
                >
                  {choice.name}
                  {isComing && <Icon of={IconCheck} tone="active" />}
                </Button>
              );
            })}
          </Stack>
        )}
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
