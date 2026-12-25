import { useMediaQuery } from '@mantine/hooks';
import { IconCircleFilled } from '@tabler/icons-react';
import { useFamily, useFrame, useOpenSheet } from '@/shared/board';
import { Button, FitList, Icon, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PersonTodoList, Todo } from '@/lib/wire';
import { useTodoList } from '../api/useTodoList';
import { useTodoToggle } from '../api/useTodoToggle';
import { TodoLine } from '../tasks/TodoRows';
import { LOG_SHEET } from '../log/ids';
import { useLogDot } from '../log/useLogDot';
import { entriesOf, todosOf } from './entries';
import { NoticeLine } from './NoticeLine';
import { TODO_SHEET } from './ids';

function Body({
  list,
  items,
  personId,
}: {
  list: PersonTodoList;
  items: readonly Todo[];
  personId: number;
}) {
  const isPhone = useMediaQuery('(max-width: 36em)');
  const people = useFamily().people;
  const { toggle, dialogs } = useTodoToggle(todosOf(list, items), personId);
  const { open } = useOpenSheet();
  const entries = entriesOf(list, items, people, { isFull: false, withComingUp: false });
  const hasNew = useLogDot(personId).data === true;
  return (
    <Tile
      label="To do"
      count={list.left}
      countLabel="left"
      onOpen={() => {
        open(TODO_SHEET, String(personId));
      }}
      actions={
        <Button
          kind="bare"
          size="compact-sm"
          onClick={() => {
            open(LOG_SHEET, String(personId));
          }}
          rightSection={
            hasNew ? (
              <span role="img" aria-label="New">
                <Icon of={IconCircleFilled} size="xs" tone="active" />
              </span>
            ) : null
          }
        >
          Log
        </Button>
      }
    >
      {list.left === 0 ? <Text tone="quiet">Nothing left today.</Text> : null}
      <FitList
        label="To do"
        noun="to-dos"
        isSpread={!isPhone}
        items={entries}
        keyOf={(entry) => entry.key}
        onMore={() => {
          open(TODO_SHEET, String(personId));
        }}
      >
        {(entry) =>
          entry.kind === 'todo' ? (
            <TodoLine todo={entry.row} onToggle={toggle} />
          ) : (
            <NoticeLine notice={entry.notice} />
          )
        }
      </FitList>
      {dialogs}
    </Tile>
  );
}

/**
What is left for the person whose board this is, as the server lists it: what
is overdue, what is today, and their notices. The number on the tile is the
server's, the same as on their face. The rest opens in the list sheet.
*/
export function TodoTile() {
  const personId = useFrame()?.personId;
  const query = useTodoList(personId);
  if (personId === undefined) return null;
  return (
    <QueryState query={query} errorTitle="Could not load to-dos">
      {({ list, items }) =>
        list ? (
          <Body list={list} items={items} personId={personId} />
        ) : (
          <Tile label="To do">{null}</Tile>
        )
      }
    </QueryState>
  );
}

/**
The tile with made-up rows, for the gallery: nothing is asked of the server.
*/
export function TodoPreview() {
  return (
    <Tile label="To do" count={2} countLabel="left">
      <TodoLine
        todo={{ id: 'a', title: 'Call the dentist', isDone: false, detail: 'To-do · Today' }}
        onToggle={() => undefined}
      />
      <TodoLine
        todo={{ id: 'b', title: 'Feed the dogs', isDone: false, detail: 'Chore · Today' }}
        onToggle={() => undefined}
      />
    </Tile>
  );
}
