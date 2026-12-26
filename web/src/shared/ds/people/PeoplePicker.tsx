import { Group } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import press from '../internal/press.module.css';
import { PersonAvatar } from './PersonAvatar';

interface PeoplePickerProperties {
  /**
  Who to offer. Whom a reader may pick (a kid only their own face) is the
  caller's rule: it passes only those.
  */
  people: readonly { id: number; name: string; color: string }[];
  picked: readonly number[];
  /**
  Called with who is picked after a tap.
  */
  onChange: (picked: readonly number[]) => void;
  /**
  Names the row for a screen reader: "For", "Who".
  */
  label: string;
  /**
  One at a time: a tap picks that face alone. Left out, several.
  */
  isSingle?: boolean;
}

/**
Faces to pick one or several people with, in a row that wraps. A picked face
is filled with the accent and carries a check; a tap again unpicks it. Each
face is a finger's size at the wall and on a phone. `WhoDialog` asks once and
closes; this stays, inside a form.
*/
export function PeoplePicker({
  people,
  picked,
  onChange,
  label,
  isSingle,
}: PeoplePickerProperties) {
  return (
    <Group gap="xs" role="group" aria-label={label}>
      {people.map((person) => {
        const isPicked = picked.includes(person.id);
        return (
          <Panel
            key={person.id}
            component="button"
            type="button"
            kind={isPicked ? 'accent' : 'outlined'}
            className={press['press']}
            px="xs"
            py="xs"
            aria-pressed={isPicked}
            aria-label={person.name}
            onClick={() => {
              if (isPicked) onChange(picked.filter((id) => id !== person.id));
              else onChange(isSingle ? [person.id] : [...picked, person.id]);
            }}
          >
            <Group gap="xs" wrap="nowrap">
              <PersonAvatar name={person.name} color={person.color} size="lg" />
              <Text kind={isPicked ? 'strong' : 'body'}>{person.name}</Text>
              {isPicked ? <Icon of={IconCheck} /> : null}
            </Group>
          </Panel>
        );
      })}
    </Group>
  );
}
