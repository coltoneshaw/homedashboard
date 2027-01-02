import { IconChevronRight, IconSalad } from '@tabler/icons-react';
import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { useParams } from 'react-router';
import { Page, useNow, useShouldShowParentButtons } from '@/shared/board';
import { Button, Icon, Panel, PersonAvatar, PressRow, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PeopleContact } from '@/lib/wire';
import { DetailsDialog } from './DetailsDialog';
import { KIND_ICONS } from './kindIcons';
import { PersonForm } from './PersonForm';
import { comingOf, dayWords, glanceWords, kindWords } from './peopleWords';
import { usePerson } from './usePeople';

/**
A person's own page: who they are and their next date up top, what to know
(food, dates) in About, and for a parent the private part behind one row.
*/
export function PersonPage() {
  const id = Number(useParams()['id']);
  const person = usePerson(id);
  const canChange = useShouldShowParentButtons();
  const [isEditing, setIsEditing] = useState(false);
  return (
    <Page
      actions={
        canChange ? (
          <Button
            onClick={() => {
              setIsEditing(true);
            }}
          >
            Edit
          </Button>
        ) : undefined
      }
    >
      <QueryState query={person} errorTitle="Could not load this person">
        {(contact) => (
          <>
            <PersonView person={contact} />
            {isEditing ? (
              <PersonForm
                person={contact}
                opened
                onClose={() => {
                  setIsEditing(false);
                }}
              />
            ) : null}
          </>
        )}
      </QueryState>
    </Page>
  );
}

function PersonView({ person }: { person: PeopleContact }) {
  const { today } = useNow();
  const [isOpen, setIsOpen] = useState(false);
  const { next } = person;
  const food = [person.likes, person.allergies].filter((line) => line !== undefined);
  return (
    <Stack gap="xl">
      <Group gap="xl" wrap="nowrap">
        <PersonAvatar name={person.name} size="xl" />
        <Stack gap="xs">
          <Title order={2}>{person.name}</Title>
          {person.who === undefined ? null : (
            <Text size="xl" tone="quiet">
              {person.who}
            </Text>
          )}
          {next === undefined ? null : (
            <Group gap="sm" wrap="nowrap">
              <Icon of={KIND_ICONS[next.kind]} tone={next.daysAway <= 1 ? 'attention' : 'active'} />
              <Text
                kind="strong"
                size="xl"
                {...(next.daysAway <= 1 && { tone: 'attention' as const })}
              >
                {glanceWords(next)}
              </Text>
            </Group>
          )}
        </Stack>
      </Group>
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg">
        <Panel kind="outlined" p="xl">
          <Stack gap="lg">
            <Title order={4}>About</Title>
            {person.likes === undefined ? null : (
              <Group gap="sm" wrap="nowrap" align="flex-start">
                <Icon of={IconSalad} />
                <Stack gap={0}>
                  <Text size="lg">Likes {person.likes}</Text>
                </Stack>
              </Group>
            )}
            {person.allergies === undefined ? null : (
              <Text size="lg" kind="strong">
                Allergic to {person.allergies}
              </Text>
            )}
            {person.dates.map((date) => {
              const coming = comingOf(date, today);
              return (
                <Group key={date.id} gap="sm" wrap="nowrap" align="flex-start">
                  <Icon of={KIND_ICONS[date.kind]} />
                  <Stack gap={0}>
                    <Text size="lg">{kindWords(date)}</Text>
                    <Text size="md" tone="quiet">
                      {dayWords(date, true)}, {coming.daysAway} days away
                    </Text>
                  </Stack>
                </Group>
              );
            })}
            {food.length === 0 && person.dates.length === 0 ? (
              <Text tone="quiet">Nothing yet</Text>
            ) : null}
          </Stack>
        </Panel>
        {person.details === undefined ? null : (
          <Stack>
            <Panel kind="outlined" p="xl">
              <PressRow
                w="100%"
                onClick={() => {
                  setIsOpen(true);
                }}
              >
                <Group justify="space-between" wrap="nowrap">
                  <Title order={4}>Details</Title>
                  <Icon of={IconChevronRight} />
                </Group>
              </PressRow>
            </Panel>
          </Stack>
        )}
      </SimpleGrid>
      {isOpen && person.details !== undefined ? (
        <DetailsDialog
          id={person.id}
          name={person.name}
          details={person.details}
          onClose={() => {
            setIsOpen(false);
          }}
        />
      ) : null}
    </Stack>
  );
}
