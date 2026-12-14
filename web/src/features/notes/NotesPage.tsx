import { ActionIcon, Button, Card, Group, Stack, Text, TextInput, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { IconTrash } from '@tabler/icons-react';
import { useState, type SubmitEvent } from 'react';
import { QueryState } from '@/shared/ui/QueryState';
import { useCreateNote, useDeleteNote, useNotes } from './useNotes';

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });

/**
The sample feature: a list, a create form and a delete, which between them
exercise the API client, the generated wire types, the query hooks, huma's
validation errors and the database. Replace it with your first real feature.
*/
export function NotesPage() {
  const notes = useNotes();
  const noteCreation = useCreateNote();
  const noteDeletion = useDeleteNote();
  const [draft, setDraft] = useState('');

  const onSubmit = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    noteCreation.mutate(
      { body: draft.trim() },
      {
        onSuccess: () => {
          setDraft('');
        },
        onError: (error) => {
          notifications.show({
            color: 'red',
            title: 'Could not add the note',
            message: error.message,
          });
        },
      },
    );
  };

  return (
    <Stack maw={720} mx="auto">
      <Title order={2}>Notes</Title>

      <form onSubmit={onSubmit}>
        <Group align="flex-end">
          <TextInput
            label="New note"
            value={draft}
            onChange={(event) => {
              setDraft(event.currentTarget.value);
            }}
            style={{ flex: 1 }}
            maxLength={2000}
          />
          <Button type="submit" loading={noteCreation.isPending} disabled={draft.trim() === ''}>
            Add
          </Button>
        </Group>
      </form>

      <QueryState query={notes} errorTitle="Could not load notes">
        {({ notes: list }) =>
          list.length === 0 ? (
            <Text c="dimmed">No notes yet.</Text>
          ) : (
            list.map((note) => (
              <Card key={note.id} withBorder padding="sm">
                <Group justify="space-between" wrap="nowrap">
                  <div>
                    <Text>{note.body}</Text>
                    <Text size="xs" c="dimmed">
                      {dateFormat.format(new Date(note.createdAt))}
                    </Text>
                  </div>
                  <ActionIcon
                    variant="subtle"
                    color="red"
                    aria-label={`Delete note: ${note.body}`}
                    loading={noteDeletion.isPending && noteDeletion.variables === note.id}
                    onClick={() => {
                      noteDeletion.mutate(note.id);
                    }}
                  >
                    <IconTrash size={16} />
                  </ActionIcon>
                </Group>
              </Card>
            ))
          )
        }
      </QueryState>
    </Stack>
  );
}
