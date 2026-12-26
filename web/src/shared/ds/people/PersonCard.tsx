import { Group, Stack, UnstyledButton } from '@mantine/core';
import type { ReactNode } from 'react';
import { IconPlus } from '@tabler/icons-react';
import { IconButton } from '../base/IconButton';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { Tile } from '../layout/Tile';
import scale from '../layout/tileType.module.css';
import { FitList } from '../lists/FitList';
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
  One line about their goal this week: "Read 20 books · 12 done". Left out
  on a card with room for the list alone.
  */
  goal?: string;
  /**
  The goal's drawing: a Segments, PaceBar or MarkRow.
  */
  goalDrawing?: ReactNode;
  /**
  How many they have left today, when the server has said. Left out, the rows not done.
  */
  left?: number;
  /**
  What to say when they have nothing to do at all: "Nothing to do today".
  */
  empty?: string;
  /**
  Opens the person's whole list: "+N more" opens it. With no `onOpenPage`,
  their name is a button for it too.
  */
  onOpen?: () => void;
  /**
  Opens the person's own page. With it, their face and name are a button for
  it, and "+N more" still opens the whole list.
  */
  onOpenPage?: () => void;
  /**
  Adds a to-do for this person: a small plus beside their name.
  */
  onAdd?: () => void;
}

/**
One person's corner of the Today screen, in their color: what is left for
them today, and one goal. Their list is a FitList: whole rows, each label
whole, then "+N more", which opens the whole list.
*/
export function PersonCard({
  name,
  color,
  todos,
  onToggle,
  goal,
  goalDrawing,
  left: leftToday,
  empty,
  onOpen,
  onOpenPage,
  onAdd,
}: PersonCardProperties) {
  const left = leftToday ?? todos.filter((todo) => !todo.isDone).length;
  const who = (
    <Group gap="sm" wrap="nowrap">
      <PersonAvatar name={name} color={color} />
      <Stack gap={0}>
        <Title order={3} className={pick(scale, 'name')}>
          {name}
        </Title>
        <Text size="sm">
          {left === 0 ? 'All done' : `${String(left)} of ${String(todos.length)} left`}
        </Text>
      </Stack>
    </Group>
  );
  let opener = who;
  if (onOpenPage) {
    opener = (
      <UnstyledButton aria-label={`Open ${name}'s page`} onClick={onOpenPage}>
        {who}
      </UnstyledButton>
    );
  } else if (onOpen) {
    opener = (
      <UnstyledButton aria-label={`Open ${name}'s list`} onClick={onOpen}>
        {who}
      </UnstyledButton>
    );
  }
  return (
    <Tile color={color} name={name}>
      {/* The name line sits close over the list: the list's room is the card's to give. */}
      <Stack gap="xs" flex={1} mih={0}>
        <Group gap="xs" wrap="nowrap" justify="space-between" align="flex-start">
          {opener}
          {onAdd ? (
            <IconButton icon={IconPlus} label={`Add a to-do for ${name}`} onClick={onAdd} />
          ) : null}
        </Group>
        {empty && todos.length === 0 ? <Text tone="quiet">{empty}</Text> : null}
        <FitList
          label={`${name}'s list`}
          noun="to-dos"
          items={todos}
          keyOf={(todo) => todo.id}
          signature={todos.map((todo) => (todo.isDone ? 'd' : '')).join(',')}
          {...(onOpen ? { onMore: onOpen } : {})}
        >
          {(todo) => (
            <TickRow
              label={todo.title}
              says={`${todo.title}. ${todo.isDone ? 'Done.' : 'Not done yet.'}`}
              isDone={todo.isDone}
              onChange={(isDone) => {
                onToggle(todo.id, isDone);
              }}
            />
          )}
        </FitList>
      </Stack>
      {goal ? (
        <Stack gap="xs">
          <Text size="sm">{goal}</Text>
          {goalDrawing}
        </Stack>
      ) : null}
    </Tile>
  );
}
