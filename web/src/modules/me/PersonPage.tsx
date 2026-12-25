import { useMediaQuery } from '@mantine/hooks';
import { Box, Center, Group, Stack, UnstyledButton } from '@mantine/core';
import { Link, useNavigate, useParams } from 'react-router';
import { BoardPage, Page, useFamily, useSession } from '@/shared/board';
import type { FamilyPerson, Placement } from '@/shared/board';
import { Callout, FacePicker, PersonAvatar, Text, Tile, Title } from '@/shared/ds';

/**
The household's name, when the server has one, heading the faces to tap. Nothing is drawn without one.
*/
function HouseholdName() {
  const name = useSession().data?.householdName ?? '';
  if (name === '') return null;
  return (
    <Title order={2} ta="center" mb="lg">
      {name}
    </Title>
  );
}

/**
What a grown-up's dashboard shows until it is arranged: their day and quick
list, their jobs and stars, and their goals. The tiles that belong to other
modules are named here only by id.
*/
const grownUp: readonly Placement[] = [
  { id: 'me.todos', widget: 'me.todos', size: '2x2' },
  { id: 'me.day', widget: 'me.day', size: '2x2' },
  { id: 'chores.mine', widget: 'chores.mine', size: '2x2' },
  { id: 'goals.mine', widget: 'goals.mine', size: '2x2' },
  { id: 'chores.stars', widget: 'chores.stars', size: '2x1' },
  // What waits on a parent. A tile of another module, named by its id; the server
  // sends a reader only what they may see.
  { id: 'movies.waiting', widget: 'movies.waiting', size: '2x1' },
];

/**
A kid's starts with the very next thing in huge type, and ends with their
list, where they add their own to-dos.
*/
const kid: readonly Placement[] = [
  { id: 'me.next', widget: 'me.next', size: '2x1' },
  { id: 'me.todos', widget: 'me.todos', size: '2x2' },
  { id: 'chores.mine', widget: 'chores.mine', size: '2x2' },
  { id: 'goals.mine', widget: 'goals.mine', size: '2x2' },
  { id: 'me.day', widget: 'me.day', size: '2x1' },
  { id: 'chores.stars', widget: 'chores.stars', size: '2x1' },
];

/**
One person's board, with the way to someone else's and back to Today.
*/
function PersonBoard({
  person,
  people,
}: {
  person: FamilyPerson;
  people: readonly FamilyPerson[];
}) {
  // Beside the shell's three icons a phone has room for the name alone.
  const isPhone = useMediaQuery('(max-width: 36em)');
  return (
    <BoardPage
      board={`me.${person.id}`}
      defaults={person.isKid ? kid : grownUp}
      title={isPhone ? person.name : `${person.name}'s day`}
      lead={<PersonAvatar name={person.name} color={person.color} size="xl" />}
      actions={
        <>
          <Group
            gap="xs"
            wrap="nowrap"
            role="group"
            aria-label="Switch to someone else"
            visibleFrom="sm"
          >
            <Text size="sm" kind="strong" visibleFrom="lg">
              Switch to
            </Text>
            {people
              .filter((each) => each.id !== person.id)
              .map((each) => (
                <UnstyledButton
                  key={each.id}
                  component={Link}
                  to={`/me/${each.id}`}
                  aria-label={`Switch to ${each.name}`}
                >
                  {/* A touch target: the wall's size, whatever the face inside. */}
                  <Center miw="var(--wall-touch)" mih="var(--wall-touch)">
                    <PersonAvatar name={each.name} color={each.color} />
                  </Center>
                </UnstyledButton>
              ))}
          </Group>
        </>
      }
      personId={person.id}
    />
  );
}

/**
One person's own dashboard, reached by tapping their face in the dock: a
board of their day, their jobs and stars, and their goals. A kid gets the
very next thing in huge type; a grown-up can
arrange the board. Both get a to-do list. What is on it comes from the other
modules as widgets that show whoever the board is for.
*/
export function PersonPage() {
  const navigate = useNavigate();
  const { personId } = useParams();
  const { people, status } = useFamily();

  // Until the family is named, nobody can be told they are not in it.
  if (status === 'loading') return <Page>{null}</Page>;
  if (status === 'failed') {
    return (
      <Page>
        <Callout kind="error" title="Could not load the family" />
      </Page>
    );
  }
  const person = people.find((candidate) => String(candidate.id) === personId);
  if (!person) {
    return (
      <Page title="Nobody here by that name">
        <Stack flex={1} justify="center">
          <Tile label="Who are you?" hint="Tap your face" h="auto">
            <Box py="xl">
              <HouseholdName />
              <FacePicker
                people={people}
                onPick={(id) => {
                  void navigate(`/me/${id}`);
                }}
              />
            </Box>
          </Tile>
        </Stack>
      </Page>
    );
  }

  // A board per person: switching to someone else starts their own arranging.
  return <PersonBoard key={person.id} person={person} people={people} />;
}
