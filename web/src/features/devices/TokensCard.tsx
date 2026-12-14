import {
  Alert,
  Button,
  Card,
  Code,
  CopyButton,
  Group,
  Modal,
  NativeSelect,
  Stack,
  Table,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { useState } from 'react';
import type { ApiToken, ApiTokenCreated, ApiTokenInput } from '@/lib/wire';
import { useSession } from '@/shared/session/useSession';
import { formatDateTime } from '@/shared/time/format';
import { ConfirmDelete } from '@/shared/ui/ConfirmDelete';
import { QueryState } from '@/shared/ui/QueryState';
import { TOKEN_SCOPES, labelOf } from './labels';
import { useCreateToken, useRevokeToken, useTokens } from './useTokens';

type Open = { kind: 'none' } | { kind: 'add' } | { kind: 'secret'; created: ApiTokenCreated };

const CLOSED: Open = { kind: 'none' };

/**
The service tokens: how another system, such as Home Assistant, calls the API
without a screen or a PIN.
*/
export function TokensCard() {
  const session = useSession();
  const tokens = useTokens();
  const revoke = useRevokeToken();
  const [open, setOpen] = useState<Open>(CLOSED);
  const close = () => {
    setOpen(CLOSED);
  };

  return (
    <Card withBorder component="section" aria-labelledby="tokens-title">
      <Stack gap="sm">
        <Group justify="space-between" align="flex-start">
          <div>
            <Title order={3} id="tokens-title">
              Service tokens
            </Title>
            <Text c="dimmed" size="sm">
              For other systems, such as Home Assistant, to call the API.
            </Text>
          </div>
          <Button
            variant="default"
            onClick={() => {
              setOpen({ kind: 'add' });
            }}
          >
            Add a token
          </Button>
        </Group>
        {revoke.isError && (
          <Alert
            color="red"
            title="Could not revoke it"
            role="alert"
            withCloseButton
            closeButtonLabel="Dismiss"
            onClose={revoke.reset}
          >
            {revoke.error.message}
          </Alert>
        )}
        <QueryState query={tokens} errorTitle="Could not load the tokens">
          {(list) =>
            list.length === 0 ? (
              <Text c="dimmed">No service tokens.</Text>
            ) : (
              <Table.ScrollContainer minWidth={600}>
                <Table
                  verticalSpacing="sm"
                  highlightOnHover
                  styles={{ th: { whiteSpace: 'nowrap' }, td: { whiteSpace: 'nowrap' } }}
                >
                  <Table.Thead>
                    <Table.Tr>
                      <Table.Th>Name</Table.Th>
                      <Table.Th>May</Table.Th>
                      <Table.Th>Last used</Table.Th>
                      <Table.Th>Made</Table.Th>
                      <Table.Th aria-label="Actions" />
                    </Table.Tr>
                  </Table.Thead>
                  <Table.Tbody>
                    {list.map((token: ApiToken) => (
                      <Table.Tr key={token.id}>
                        <Table.Td>
                          <Text fw={600}>{token.name}</Text>
                        </Table.Td>
                        <Table.Td>{labelOf(TOKEN_SCOPES, token.scope)}</Table.Td>
                        <Table.Td>
                          {token.lastUsedAt === undefined
                            ? 'Never'
                            : formatDateTime(new Date(token.lastUsedAt), session.timezone)}
                        </Table.Td>
                        <Table.Td>
                          {formatDateTime(new Date(token.createdAt), session.timezone)}
                        </Table.Td>
                        <Table.Td>
                          <Group justify="flex-end">
                            <ConfirmDelete
                              label="Revoke"
                              title={`Revoke ${token.name}?`}
                              message="Whatever uses it is refused from now on. This cannot be undone."
                              busy={revoke.isPending && revoke.variables === token.id}
                              onConfirm={() => {
                                revoke.mutate(token.id);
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
      </Stack>

      <Modal
        opened={open.kind !== 'none'}
        onClose={close}
        title={open.kind === 'secret' ? `Token for ${open.created.token.name}` : 'Add a token'}
        centered
      >
        {open.kind === 'add' && (
          <TokenForm
            onCreated={(created) => {
              setOpen({ kind: 'secret', created });
            }}
            onDone={close}
          />
        )}
        {open.kind === 'secret' && (
          <Stack gap="sm">
            <Text>Give this to the other system as a bearer token.</Text>
            <Code block style={{ wordBreak: 'break-all', whiteSpace: 'pre-wrap' }}>
              {open.created.secret}
            </Code>
            <Alert color="yellow">
              It is shown once. If it is lost, revoke it and make another.
            </Alert>
            <Group justify="flex-end">
              <CopyButton value={open.created.secret}>
                {({ copied, copy }) => (
                  <Button variant="default" onClick={copy}>
                    {copied ? 'Copied' : 'Copy the token'}
                  </Button>
                )}
              </CopyButton>
              <Button onClick={close}>Done</Button>
            </Group>
          </Stack>
        )}
      </Modal>
    </Card>
  );
}

interface TokenFormProperties {
  onCreated: (created: ApiTokenCreated) => void;
  onDone: () => void;
}

function TokenForm({ onCreated, onDone }: TokenFormProperties) {
  const create = useCreateToken();
  const form = useForm<ApiTokenInput>({
    initialValues: { name: '', scope: 'read' },
    validate: {
      name: (value) => {
        const name = value.trim();
        if (name === '') return 'Give it a name';
        return name.length > 60 ? 'At most 60 characters' : null;
      },
    },
  });
  return (
    <form
      onSubmit={form.onSubmit((values) => {
        create.mutate({ name: values.name.trim(), scope: values.scope }, { onSuccess: onCreated });
      })}
      noValidate
    >
      <Stack gap="sm">
        {create.isError && (
          <Alert color="red" title="Could not make it" role="alert">
            {create.error.message}
          </Alert>
        )}
        <TextInput
          label="Name"
          description="What will use it, such as Home Assistant"
          required
          maxLength={60}
          {...form.getInputProps('name')}
        />
        <NativeSelect
          label="What it may do"
          description="Give it the least that works"
          data={TOKEN_SCOPES}
          {...form.getInputProps('scope')}
        />
        <Group justify="flex-end">
          <Button variant="default" onClick={onDone}>
            Cancel
          </Button>
          <Button type="submit" loading={create.isPending}>
            Make the token
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
