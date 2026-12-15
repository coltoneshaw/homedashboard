import { Box, Group, Stack, TextInput } from '@mantine/core';
import { useState } from 'react';
import { Button, Text, TickRow, Tile } from '@/shared/ds';

interface QuickTodosProperties {
  todos: readonly { id: string; title: string; isDone: boolean }[];
  onToggle: (id: string, isDone: boolean) => void;
  onAdd: (title: string) => void;
}

/**
A grown-up's own short list: tick things off, and type a new one to add it.
*/
export function QuickTodos({ todos, onToggle, onAdd }: QuickTodosProperties) {
  const [draft, setDraft] = useState('');
  const left = todos.filter((todo) => !todo.isDone).length;
  return (
    <Tile label="Quick to-dos" hint={left === 0 ? 'All done' : `${left} to go`}>
      {todos.length === 0 ? <Text tone="quiet">Nothing on the list.</Text> : null}
      <Stack gap="xs">
        {todos.map((todo) => (
          <TickRow
            key={todo.id}
            label={todo.title}
            isDone={todo.isDone}
            onChange={(isDone) => {
              onToggle(todo.id, isDone);
            }}
          />
        ))}
      </Stack>
      <Box
        component="form"
        mt="auto"
        onSubmit={(event) => {
          event.preventDefault();
          const title = draft.trim();
          if (title === '') return;
          onAdd(title);
          setDraft('');
        }}
      >
        <Group gap="sm" wrap="nowrap">
          <TextInput
            flex={1}
            size="md"
            aria-label="New to-do"
            placeholder="Add a to-do"
            value={draft}
            onChange={(event) => {
              setDraft(event.currentTarget.value);
            }}
          />
          <Button type="submit" size="md" kind="family">
            Add
          </Button>
        </Group>
      </Box>
    </Tile>
  );
}
