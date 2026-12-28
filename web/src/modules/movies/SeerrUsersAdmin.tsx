import { Group, NativeSelect, Stack } from '@mantine/core';
import { Link } from 'react-router';
import { ApiError } from '@/lib/api';
import { useFamily } from '@/shared/board';
import { DataTable, PersonAvatar, Text, TextLink, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useMapSeerrUser, useSeerrUsers } from './useSeerrUsers';

const NOBODY = '';

/**
Admin, Movies: which person each Seerr user is, so a film asked for in Seerr
shows that person's face. A person may be more than one Seerr user.
*/
export function SeerrUsersAdmin() {
  const query = useSeerrUsers();
  const family = useFamily();
  const map = useMapSeerrUser();

  // Not connected is a state, not a failure: said plainly, with the way to connect.
  // Admin's own short words: the server's longer sentence is for other screens.
  if (query.error instanceof ApiError && query.error.status === 409) {
    return (
      <Stack gap="xs">
        <Title order={3}>Seerr users</Title>
        <Text>
          Seerr is not connected.{' '}
          <TextLink component={Link} to="/admin/integrations">
            Integrations
          </TextLink>
        </Text>
      </Stack>
    );
  }

  const failed = map.error ? map.variables.id : undefined;

  return (
    <Stack gap="xs">
      <Title order={3}>Seerr users</Title>
      <QueryState query={query} errorTitle="Could not load Seerr users">
        {(users) => (
          <DataTable
            columns={[
              { header: 'Seerr user', isRowHeader: true, cell: (user) => user.name },
              {
                header: 'Person',
                cell: (user) => {
                  const person = family.people.find((one) => one.id === user.personId);
                  return (
                    <Stack gap={4}>
                      <Group gap="xs" wrap="nowrap">
                        {person && (
                          <PersonAvatar name={person.name} color={person.color} size="sm" />
                        )}
                        <NativeSelect
                          aria-label={`Person for ${user.name}`}
                          value={user.personId === undefined ? NOBODY : String(user.personId)}
                          data={[
                            { value: NOBODY, label: 'Nobody' },
                            ...family.people.map((one) => ({
                              value: String(one.id),
                              label: one.name,
                            })),
                          ]}
                          disabled={map.isPending && map.variables.id === user.id}
                          onChange={(event) => {
                            const chosen = event.currentTarget.value;
                            map.mutate({
                              id: user.id,
                              personId: chosen === NOBODY ? null : Number(chosen),
                            });
                          }}
                        />
                      </Group>
                      {failed === user.id && map.error && (
                        <Text size="sm" tone="attention" role="alert">
                          {map.error.message}
                        </Text>
                      )}
                    </Stack>
                  );
                },
              },
            ]}
            rows={users}
            rowKey={(user) => user.id}
            minWidth={360}
            empty="No Seerr users"
          />
        )}
      </QueryState>
    </Stack>
  );
}
