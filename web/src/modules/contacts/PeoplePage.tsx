import { IconLock } from '@tabler/icons-react';
import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { Page, useShouldShowParentButtons } from '@/shared/board';
import { Button, Icon, Notice, PersonAvatar, Panel, PressRow, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PeopleContact } from '@/lib/wire';
import { KIND_ICONS } from './kindIcons';
import { PersonDialog } from './PersonDialog';
import { PersonForm } from './PersonForm';
import { dateWords, glanceWords } from './peopleWords';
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
                <Stack align="center" justify="center" mih="60vh">
                  <Notice
                    kind="empty"
                    title="No people yet"
                    action={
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
                  />
                </Stack>
              ) : (
                <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} spacing="lg">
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
  const isSoon = next !== undefined && next.daysAway <= 1;
  return (
    <Panel kind="outlined" p={0} h="100%">
      <PressRow w="100%" h="100%" p="xl" mih="calc(var(--mantine-spacing-xl) * 6)" onClick={onOpen}>
        <Stack gap="md" w="100%" h="100%" justify="space-between">
          <Group gap="md" wrap="nowrap" align="center">
            <PersonAvatar name={person.name} color="gray" size="xl" />
            <Stack gap={0} style={{ minWidth: 0 }}>
              <Text kind="strong" size="xl">
                {person.name}
              </Text>
              <Group gap="xs" wrap="nowrap">
                <Text size="lg" tone="quiet">
                  {person.who ?? ''}
                </Text>
                {person.isParentsOnly ? (
                  <>
                    <Icon of={IconLock} size="sm" tone="quiet" />
                    <Text size="md" tone="quiet">
                      Parents
                    </Text>
                  </>
                ) : null}
              </Group>
            </Stack>
          </Group>
          {next === undefined ? null : (
            <Stack gap={0}>
              <Group gap="xs" wrap="nowrap" align="center">
                <Icon of={KIND_ICONS[next.kind]} size="md" tone={isSoon ? 'attention' : 'active'} />
                <Text kind="strong" size="xl" tone={isSoon ? 'attention' : 'plain'}>
                  {glanceWords(next)}
                </Text>
              </Group>
              <Text size="lg" tone="quiet">
                {dateWords(next)}
              </Text>
            </Stack>
          )}
        </Stack>
      </PressRow>
    </Panel>
  );
}
