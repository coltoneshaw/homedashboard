import { Group, Stack, UnstyledButton } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { Tile } from '../layout/Tile';
import { TickRow } from '../tasks/TickRow';
import { PersonAvatar } from './PersonAvatar';

interface CardTodo {
  id: string;
  title: string;
  isDone: boolean;
}

interface PersonCardProperties {
  name: string;
  color: string;
  todos: readonly CardTodo[];
  onToggle: (id: string, isDone: boolean) => void;
  /**
  One line about their goal this week: "Read 20 books · 12 done".
  */
  goal?: string;
  /**
  The goal's drawing: a Segments, PaceBar or MarkRow.
  */
  goalDrawing?: ReactNode;
  /**
  The most tasks the card lists. The rest stay off the card, and the ones
  still to do are counted beside their name. Leave out to list them all.
  */
  limit?: number;
  /**
  Opens the person's whole list. With it, their name is a button.
  */
  onOpen?: () => void;
}

/**
One person's corner of the Today screen, in their colour: what is left for
them today, and one goal. When they have more to do than the card shows it says
how many more, and tapping their name opens the whole list.
*/
export function PersonCard({
  name,
  color,
  todos,
  onToggle,
  goal,
  goalDrawing,
  limit,
  onOpen,
}: PersonCardProperties) {
  const left = todos.filter((todo) => !todo.isDone).length;
  const shown = limit === undefined ? todos : todos.slice(0, limit);
  const hidden = todos.slice(shown.length);
  const hiddenLeft = hidden.filter((todo) => !todo.isDone).length;
  const who = (
    <Group gap="sm" wrap="nowrap">
      <PersonAvatar name={name} color={color} />
      <Stack gap={0}>
        <Title order={3}>{name}</Title>
        <Text size="sm">
          {left === 0 ? 'All done' : `${left} left`}
          {hiddenLeft > 0 ? ` · ${hiddenLeft} more inside` : ''}
        </Text>
      </Stack>
    </Group>
  );
  return (
    <Tile color={color} name={name}>
      {onOpen ? (
        <UnstyledButton aria-label={`Open ${name}'s list`} onClick={onOpen}>
          {who}
        </UnstyledButton>
      ) : (
        who
      )}
      <Stack gap="sm">
        {shown.map((todo) => (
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
      {goal ? (
        <Stack gap="xs" mt="auto">
          <Text size="sm">{goal}</Text>
          {goalDrawing}
        </Stack>
      ) : null}
    </Tile>
  );
}
