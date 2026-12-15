import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import { ArrangeButton, Board, Screen, useBoardLayout, useFamily } from '@/shared/board';
import type { FamilyPerson, Placement } from '@/shared/board';
import { Button, FacePicker, PageBar, PersonAvatar, SchemeToggle, Text, Tile } from '@/shared/ds';

/**
What a grown-up's dashboard shows until it is arranged: their day and quick
list, their jobs and stars, and their goals. The tiles that belong to other
modules are named here only by id.
*/
const grownUp: readonly Placement[] = [
  { id: 'me.day', widget: 'me.day', size: '2x2' },
  { id: 'chores.mine', widget: 'chores.mine', size: '2x2' },
  { id: 'goals.mine', widget: 'goals.mine', size: '2x3' },
  { id: 'me.todos', widget: 'me.todos', size: '2x1' },
  { id: 'chores.stars', widget: 'chores.stars', size: '2x1' },
];

/**
A kid's starts with the very next thing in huge type, and has no quick list.
*/
const kid: readonly Placement[] = [
  { id: 'me.next', widget: 'me.next', size: '2x1' },
  { id: 'chores.mine', widget: 'chores.mine', size: '2x2' },
  { id: 'goals.mine', widget: 'goals.mine', size: '2x3' },
  { id: 'me.day', widget: 'me.day', size: '2x2' },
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
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout(`me.${person.id}`, { defaults: person.isKid ? kid : grownUp });
  return (
    <Screen
      active=""
      header={
        <Group gap="md" wrap="nowrap" align="center">
          <PersonAvatar name={person.name} color={person.color} size="xl" />
          <Box flex={1} miw={0}>
            <PageBar
              title={`${person.name}'s day`}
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
                          <PersonAvatar name={each.name} color={each.color} />
                        </UnstyledButton>
                      ))}
                  </Group>
                  {person.isKid ? null : (
                    <>
                      <ArrangeButton
                        isArranging={isArranging}
                        onChange={setIsArranging}
                        layout={layout}
                        personId={person.id}
                      />
                      <Button component={Link} to="/admin" kind="quiet">
                        Admin
                      </Button>
                    </>
                  )}
                  <Button component={Link} to="/today">
                    Back to Today
                  </Button>
                  <SchemeToggle />
                </>
              }
            />
          </Box>
        </Group>
      }
    >
      <Board
        layout={layout}
        isArranging={isArranging}
        personId={person.id}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
      />
    </Screen>
  );
}

/**
One person's own dashboard, reached by tapping their face in the dock: a
board of their day, their jobs and stars, and their goals. A kid gets the
very next thing in huge type; a grown-up gets a quick to-do list, the way
into Admin and can arrange the board. What is on it comes from the other
modules as widgets that show whoever the board is for.
*/
export function PersonPage() {
  const navigate = useNavigate();
  const { personId } = useParams();
  const { people } = useFamily();
  const person = people.find((candidate) => String(candidate.id) === personId);

  if (!person) {
    return (
      <Screen
        active=""
        header={<PageBar title="Nobody here by that name" actions={<SchemeToggle />} />}
      >
        <Stack flex={1} justify="center">
          <Tile label="Who are you?" hint="Tap your face" h="auto">
            <Box py="xl">
              <FacePicker
                people={people}
                onPick={(id) => {
                  void navigate(`/me/${id}`);
                }}
              />
            </Box>
          </Tile>
        </Stack>
      </Screen>
    );
  }

  // A board per person: switching to someone else starts their own arranging.
  return <PersonBoard key={person.id} person={person} people={people} />;
}
