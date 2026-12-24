import { Group } from '@mantine/core';
import { PersonAvatar, Text } from '@/shared/ds';
import { useFamily } from './useFamily';

/**
How many faces a notice draws before the rest are one "+N".
*/
const MOST_FACES = 3;

const names = new Intl.ListFormat('en', { type: 'conjunction' });

/**
Whose a notice is, when it names people (`personIds`): their faces, in the
order the server sent them, at most MOST_FACES and then "+N" for the rest, so
none is cut. Only people the family holds are drawn and named in the label;
an id it does not hold adds nothing. A notice that names nobody draws nothing.
*/
export function NoticeFaces({ personIds = [] }: { personIds?: readonly number[] | undefined }) {
  const { people } = useFamily();
  const named = personIds.flatMap((id) => {
    const person = people.find((each) => each.id === id);
    return person ? [person] : [];
  });
  if (named.length === 0) return null;
  const shown = named.slice(0, MOST_FACES);
  const more = named.length - shown.length;
  return (
    <Group
      gap="xs"
      wrap="nowrap"
      flex="none"
      role="group"
      aria-label={`For ${names.format(named.map((person) => person.name))}`}
    >
      {shown.map((person) => (
        <PersonAvatar key={person.id} name={person.name} color={person.color} size="sm" />
      ))}
      {more > 0 ? (
        <Text size="sm" tone="quiet">
          {`+${String(more)}`}
        </Text>
      ) : null}
    </Group>
  );
}
