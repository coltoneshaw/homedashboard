import { Group, Stack, UnstyledButton } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { Tile } from '../layout/Tile';
import { useFitting } from '../layout/useFitting';
import fit from '../layout/fit.module.css';
import scale from '../layout/tileType.module.css';
import { TickRow } from '../tasks/TickRow';
import { PersonAvatar } from './PersonAvatar';

interface CardTodo {
  id: string;
  title: string;
  isDone: boolean;
  /**
  Whether it is still to do today when not done. Left out, it is. A row that is not is listed, but it is not counted as left.
  */
  isDue?: boolean;
}

function isLeft(todo: CardTodo): boolean {
  return !todo.isDone && todo.isDue !== false;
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
  What to say when they have nothing to do at all: "Nothing to do today".
  */
  empty?: string;
  /**
  Opens the person's whole list. With it, their name is a button.
  */
  onOpen?: () => void;
}

/**
One person's corner of the Today screen, in their color: what is left for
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
  empty,
  onOpen,
}: PersonCardProperties) {
  const left = todos.filter((todo) => isLeft(todo)).length;
  const capped = limit === undefined ? todos : todos.slice(0, limit);
  // What the card has room for, then "+N more" for the rest.
  // Short of room, the goal's drawing goes before a job does (level 1), then its line (level 2).
  const {
    ref,
    shown: room,
    level,
  } = useFitting<HTMLDivElement>(3, capped.map((todo) => todo.id).join('|'));
  const shown = capped.slice(0, room ?? capped.length);
  const hidden = todos.slice(shown.length);
  const hiddenLeft = hidden.filter((todo) => isLeft(todo)).length;
  const who = (
    <Group gap="sm" wrap="nowrap">
      <PersonAvatar name={name} color={color} />
      <Stack gap={0}>
        <Title order={3} className={pick(scale, 'name')}>
          {name}
        </Title>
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
      <Stack gap="xs" ref={ref} className={pick(fit, 'room')}>
        {empty && todos.length === 0 ? <Text tone="quiet">{empty}</Text> : null}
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
        {hidden.length > 0 ? (
          <MoreLine count={hidden.length} {...(onOpen ? { onOpen } : {})} />
        ) : null}
      </Stack>
      {goal && level < 2 ? (
        <Stack gap="xs" mt="auto">
          <Text size="sm">{goal}</Text>
          {level === 0 ? goalDrawing : null}
        </Stack>
      ) : null}
    </Tile>
  );
}
