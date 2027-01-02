import { IconLock } from '@tabler/icons-react';
import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { Page, useShouldShowParentButtons } from '@/shared/board';
import { Button, Icon, Panel, PressRow, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PeopleContact } from '@/lib/wire';
import { KIND_ICONS } from './kindIcons';
import { PersonDialog } from './PersonDialog';
import { PersonForm } from './PersonForm';
import { awayWords, nextLine } from './peopleWords';
import { usePeople } from './usePeople';

/**
People: the people in our lives beyond the house, whoever's date is next first.
Only a parent adds or edits; the server keeps "Only parents see" people from
everyone else.
*/
export function PeoplePage() {
  const people = usePeople();
  const canChange = useShouldShowParentButtons();
  const [openedId, setOpenedId] = useState<number>();
  const [mode, setMode] = useState<'add' | 'edit'>();
  return (
    <Page
      actions={
        canChange ? (
          <Button
            onClick={() => {
              setMode('add');
            }}
          >
            Add person
          </Button>
        ) : undefined
      }
    >
      <QueryState query={people} errorTitle="Could not load the people">
        {(list) => {
          const opened = list.find((each) => each.id === openedId);
          return (
            <>
              {list.length === 0 ? (
                <Text size="lg" tone="quiet">
                  {canChange ? 'No one yet. Add a person.' : 'No one yet.'}
                </Text>
              ) : (
                <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} spacing="md">
                  {list.map((person) => (
                    <PersonCard
                      key={person.id}
                      person={person}
                      onOpen={() => {
                        setOpenedId(person.id);
                      }}
                    />
                  ))}
                </SimpleGrid>
              )}
              {opened !== undefined && mode === undefined ? (
                <PersonDialog
                  person={opened}
                  {...(canChange
                    ? {
                        onEdit: () => {
                          setMode('edit');
                        },
                      }
                    : {})}
                  onClose={() => {
                    setOpenedId(undefined);
                  }}
                />
              ) : null}
              {mode === undefined ? null : (
                <PersonForm
                  {...(mode === 'edit' && opened !== undefined && { person: opened })}
                  opened
                  onClose={() => {
                    setMode(undefined);
                  }}
                />
              )}
            </>
          );
        }}
      </QueryState>
    </Page>
  );
}

function PersonCard({ person, onOpen }: { person: PeopleContact; onOpen: () => void }) {
  const { next } = person;
  return (
    <Panel kind="outlined" p={0}>
      <PressRow w="100%" p="lg" onClick={onOpen}>
        <Stack gap="xs" w="100%">
          <Group justify="space-between" wrap="nowrap" align="baseline">
            <Text kind="strong" size="xl">
              {person.name}
            </Text>
            {next === undefined ? null : (
              <Text kind="strong" size="lg" style={{ flexShrink: 0 }}>
                {awayWords(next.daysAway)}
              </Text>
            )}
          </Group>
          <Group justify="space-between" wrap="nowrap">
            <Text size="lg" tone="quiet">
              {person.who ?? ''}
            </Text>
            {person.isParentsOnly ? (
              <Group gap="xs" wrap="nowrap">
                <Icon of={IconLock} size="sm" tone="quiet" />
                <Text size="md" tone="quiet">
                  Parents
                </Text>
              </Group>
            ) : null}
          </Group>
          {next === undefined ? null : (
            <Group gap="xs" wrap="nowrap">
              <Icon of={KIND_ICONS[next.kind]} size="md" />
              <Text size="lg">{nextLine(next)}</Text>
            </Group>
          )}
        </Stack>
      </PressRow>
    </Panel>
  );
}
