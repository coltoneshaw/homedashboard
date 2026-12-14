import { Alert, Badge, Button, Group, Modal, Table, Text } from '@mantine/core';
import { useState } from 'react';
import type { PersonDetail } from '@/lib/wire';
import { usePeopleDetails } from '@/shared/people/usePeopleDetails';
import { formatMonthDay } from '@/shared/time/format';
import { AdminPage } from '@/shared/ui/AdminPage';
import { ColorSwatch } from '@/shared/ui/ColorSwatch';
import { ConfirmDelete } from '@/shared/ui/ConfirmDelete';
import { QueryState } from '@/shared/ui/QueryState';
import { PersonForm } from './PersonForm';
import { PersonPinForm } from './PersonPinForm';
import { useDeletePerson } from './usePersonMutations';

/**
What is open over the table: nothing, the form for a new person, the form for
one there is, or their PIN.
*/
type Open =
  | { kind: 'none' }
  | { kind: 'add' }
  | { kind: 'edit'; person: PersonDetail }
  | { kind: 'pin'; person: PersonDetail };

const CLOSED: Open = { kind: 'none' };

function modalTitle(open: Open): string {
  switch (open.kind) {
    case 'none': {
      return '';
    }
    case 'add': {
      return 'Add a person';
    }
    case 'edit': {
      return `Change ${open.person.name}`;
    }
    case 'pin': {
      return `${open.person.name}'s PIN`;
    }
  }
}

/**
Admin, People: who is in the household, what the wall shows of each, who is a
parent and who has a PIN.
*/
export function PeopleAdminPage() {
  const people = usePeopleDetails();
  const remove = useDeletePerson();
  const [open, setOpen] = useState<Open>(CLOSED);
  const [removedName, setRemovedName] = useState('');
  const close = () => {
    setOpen(CLOSED);
  };

  return (
    <AdminPage
      title="People"
      actions={
        <Button
          onClick={() => {
            setOpen({ kind: 'add' });
          }}
        >
          Add a person
        </Button>
      }
    >
      {remove.isError && (
        <Alert
          color="red"
          title={`Could not delete ${removedName}`}
          role="alert"
          withCloseButton
          closeButtonLabel="Dismiss"
          onClose={remove.reset}
        >
          {remove.error.message}
        </Alert>
      )}
      <QueryState query={people} errorTitle="Could not load the people">
        {(everyone) =>
          everyone.length === 0 ? (
            <Text c="dimmed">Nobody here yet. Add the first person.</Text>
          ) : (
            <Table.ScrollContainer minWidth={760}>
              <Table
                verticalSpacing="sm"
                highlightOnHover
                styles={{ th: { whiteSpace: 'nowrap' }, td: { whiteSpace: 'nowrap' } }}
              >
                <Table.Thead>
                  <Table.Tr>
                    <Table.Th>Name</Table.Th>
                    <Table.Th>Role</Table.Th>
                    <Table.Th>Birthday</Table.Th>
                    <Table.Th>Sign-in name</Table.Th>
                    <Table.Th>PIN</Table.Th>
                    <Table.Th>Order</Table.Th>
                    <Table.Th aria-label="Actions" />
                  </Table.Tr>
                </Table.Thead>
                <Table.Tbody>
                  {everyone.map((person) => (
                    <Table.Tr key={person.id}>
                      <Table.Td>
                        <Group gap="sm" wrap="nowrap">
                          <ColorSwatch
                            color={person.color}
                            label={`${person.name}'s colour`}
                            bare
                          />
                          <Text fw={600}>{person.name}</Text>
                          <Text c="dimmed" size="sm">
                            {person.initial}
                          </Text>
                          {!person.active && (
                            <Badge color="gray" variant="light">
                              Not on the wall
                            </Badge>
                          )}
                        </Group>
                      </Table.Td>
                      <Table.Td>{person.role === 'parent' ? 'Parent' : 'Kid'}</Table.Td>
                      <Table.Td>
                        {person.birthday === undefined ? '' : formatMonthDay(person.birthday)}
                      </Table.Td>
                      <Table.Td>{person.ssoSubject ?? ''}</Table.Td>
                      <Table.Td>
                        {person.hasPin ? (
                          <Badge color="teal" variant="light">
                            Has a PIN
                          </Badge>
                        ) : (
                          <Text c="dimmed" size="sm">
                            No PIN
                          </Text>
                        )}
                      </Table.Td>
                      <Table.Td>{person.sortOrder}</Table.Td>
                      <Table.Td>
                        <Group gap="xs" justify="flex-end" wrap="nowrap">
                          <Button
                            variant="default"
                            size="xs"
                            aria-label={`Change ${person.name}`}
                            onClick={() => {
                              setOpen({ kind: 'edit', person });
                            }}
                          >
                            Change
                          </Button>
                          <Button
                            variant="default"
                            size="xs"
                            aria-label={`${person.name}'s PIN`}
                            onClick={() => {
                              setOpen({ kind: 'pin', person });
                            }}
                          >
                            PIN
                          </Button>
                          <ConfirmDelete
                            title={`Delete ${person.name}?`}
                            message={`${person.name} leaves the wall for good. Stars they earned stay in the bank. If something still belongs to them this is refused: turn off "Shows on the wall" instead.`}
                            busy={remove.isPending && remove.variables === person.id}
                            onConfirm={() => {
                              setRemovedName(person.name);
                              remove.mutate(person.id);
                            }}
                          />
                        </Group>
                      </Table.Td>
                    </Table.Tr>
                  ))}
                </Table.Tbody>
              </Table>
            </Table.ScrollContainer>
          )
        }
      </QueryState>

      <Modal opened={open.kind !== 'none'} onClose={close} title={modalTitle(open)} centered>
        {open.kind === 'add' && (
          <PersonForm
            nextSortOrder={Math.max(0, ...(people.data ?? []).map((p) => p.sortOrder)) + 1}
            onDone={close}
          />
        )}
        {open.kind === 'edit' && (
          <PersonForm person={open.person} nextSortOrder={open.person.sortOrder} onDone={close} />
        )}
        {open.kind === 'pin' && <PersonPinForm person={open.person} onDone={close} />}
      </Modal>
    </AdminPage>
  );
}
