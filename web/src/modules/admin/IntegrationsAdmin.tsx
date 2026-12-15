import { Code, Group, SimpleGrid, Stack, TextInput } from '@mantine/core';
import { useState } from 'react';
import { useSearchParams } from 'react-router';
import { whenWords } from '@/lib/dates';
import type { Integration, IntegrationAccount, IntegrationRun } from '@/lib/wire';
import { useAdminPeople } from '@/shared/admin';
import { useNow, useSession } from '@/shared/board';
import {
  Badge,
  Button,
  Callout,
  ConfirmDialog,
  DataTable,
  Dialog,
  Panel,
  Text,
  Title,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import {
  useAuthorizeIntegration,
  useCheckIntegration,
  useDisconnectIntegration,
  useIntegrationRuns,
  useIntegrations,
  useSetIntegration,
  useSyncIntegration,
} from './useIntegrations';

const states = {
  planned: { words: 'Planned', tone: 'plain' },
  needs_setup: { words: 'Needs setting up', tone: 'attention' },
  needs_connecting: { words: 'Needs connecting', tone: 'attention' },
  ready: { words: 'Not tried yet', tone: 'plain' },
  connected: { words: 'Connected', tone: 'good' },
  failing: { words: 'Not answering', tone: 'urgent' },
} as const;

const causes = { timer: 'On its timer', manual: 'Asked for', check: 'A check' } as const;

/**
Where to send the browser: off the app, to the system a parent connects.
*/
function leaveFor(address: string) {
  location.assign(address);
}

/**
How an integration has been doing: when it last answered, how long it has
been failing, and when it is read next.
*/
function Health({ integration }: { integration: Integration }) {
  const { timezone } = useNow();
  const lines = [
    integration.okAt === undefined ? '' : `Last answered ${whenWords(integration.okAt, timezone)}.`,
    integration.failures > 1 ? `It has failed ${String(integration.failures)} times in a row.` : '',
    integration.nextSyncAt === undefined
      ? ''
      : `Read next ${whenWords(integration.nextSyncAt, timezone)}.`,
  ].filter((line) => line !== '');
  if (lines.length === 0) return null;
  return (
    <Text size="sm" tone="quiet">
      {lines.join(' ')}
    </Text>
  );
}

/**
The parents who have connected their own account, each with how theirs is
doing and a way to forget it.
*/
function Accounts({ integration }: { integration: Integration }) {
  const people = useAdminPeople();
  const disconnect = useDisconnectIntegration();
  const [leaving, setLeaving] = useState<IntegrationAccount>();
  if (integration.accounts.length === 0) return null;
  const nameOf = (personId: number) =>
    people.find((person) => person.id === String(personId))?.name ?? 'Someone';
  return (
    <Stack gap="xs" role="list" aria-label={`Connected to ${integration.name}`}>
      {integration.accounts.map((account) => (
        <Stack key={account.personId} gap={2} role="listitem">
          <Group justify="space-between" wrap="nowrap">
            <Group gap="xs">
              <Text>{nameOf(account.personId)}</Text>
              <Badge tone={states[account.state].tone} size="sm">
                {states[account.state].words}
              </Badge>
            </Group>
            <Button
              kind="quiet"
              size="compact-sm"
              onClick={() => {
                setLeaving(account);
              }}
            >
              Disconnect
            </Button>
          </Group>
          {account.failure ? (
            <Text size="sm" tone="quiet">
              {account.failure}
            </Text>
          ) : null}
        </Stack>
      ))}
      <ConfirmDialog
        opened={leaving !== undefined}
        title={`Disconnect ${leaving ? nameOf(leaving.personId) : ''}?`}
        confirmLabel="Disconnect"
        onClose={() => {
          setLeaving(undefined);
        }}
        onConfirm={() => {
          if (leaving) disconnect.mutate({ key: integration.key, personId: leaving.personId });
        }}
      >
        {integration.name} stops being read as them. They can connect again at any time.
      </ConfirmDialog>
    </Stack>
  );
}

/**
The fetch log of one integration: every recent attempt, newest first.
*/
function FetchLog({
  integration,
  onClose,
}: {
  integration: Integration | undefined;
  onClose: () => void;
}) {
  const runs = useIntegrationRuns(integration?.key);
  const people = useAdminPeople();
  const { timezone } = useNow();
  return (
    <Dialog
      opened={integration !== undefined}
      onClose={onClose}
      title={`Fetch log: ${integration?.name ?? ''}`}
      size="xl"
    >
      <QueryState query={runs} errorTitle="Could not load the fetch log">
        {(log) => (
          <DataTable<IntegrationRun>
            rows={log.runs}
            rowKey={(run) => run.id}
            minWidth={560}
            isPlain
            empty="Nothing has been tried yet."
            columns={[
              {
                header: 'When',
                cell: (run) => whenWords(run.startedAt, timezone),
                isRowHeader: true,
              },
              { header: 'Why', cell: (run) => causes[run.cause] },
              {
                header: 'As',
                cell: (run) =>
                  people.find((person) => person.id === String(run.personId ?? ''))?.name ?? '',
              },
              {
                header: 'How it went',
                cell: (run) =>
                  run.isOk ? (
                    <Badge tone="good" size="sm">
                      Worked
                    </Badge>
                  ) : (
                    run.failure
                  ),
              },
              { header: 'Fetched', cell: (run) => run.fetched },
              { header: 'Changed', cell: (run) => run.changed },
            ]}
          />
        )}
      </QueryState>
    </Dialog>
  );
}

/**
One outside system: what it brings, how it is doing, what the server still
needs to be started with, the fields a parent fills in, and who has
connected.
*/
function IntegrationCard({
  integration,
  onOpenLog,
}: {
  integration: Integration;
  onOpenLog: () => void;
}) {
  const set = useSetIntegration();
  const check = useCheckIntegration();
  const sync = useSyncIntegration();
  const authorize = useAuthorizeIntegration();
  const session = useSession();
  const [typed, setTyped] = useState<Record<string, string>>({});
  const state = states[integration.state];
  const valueOf = (key: string, kept: string) => typed[key] ?? kept;
  const isChanged = integration.fields.some(
    (field) => valueOf(field.key, field.value) !== field.value,
  );
  const error = set.error ?? check.error ?? sync.error ?? authorize.error;
  const isSetUp = integration.state !== 'needs_setup';
  const canAsk = isSetUp && integration.state !== 'needs_connecting' && !isChanged;
  const isMine = integration.accounts.some(
    (account) => account.personId === session.data?.personId,
  );
  return (
    <Panel kind="outlined" p="md" role="listitem" aria-label={integration.name}>
      <Stack gap="sm">
        <Group justify="space-between" wrap="nowrap" align="flex-start">
          <Title order={3} size="h4">
            {integration.name}
          </Title>
          <Badge tone={state.tone}>{state.words}</Badge>
        </Group>
        <Text tone="quiet">{integration.detail}</Text>
        {integration.failure ? (
          <Callout kind="error" title="The last try failed">
            {integration.failure}
          </Callout>
        ) : null}
        {integration.missingEnv.length > 0 ? (
          <Callout kind="info" title="The server needs starting with">
            <Stack gap={4}>
              {integration.missingEnv.map((name) => (
                <Code key={name}>{name}</Code>
              ))}
              <Text size="sm" tone="quiet">
                Secrets are given to the server, never typed here.
              </Text>
            </Stack>
          </Callout>
        ) : null}
        <Health integration={integration} />
        {integration.fields.map((field) => (
          <TextInput
            key={field.key}
            label={field.label}
            description={field.help}
            required={field.isRequired}
            value={valueOf(field.key, field.value)}
            onChange={(event) => {
              setTyped({ ...typed, [field.key]: event.currentTarget.value });
            }}
          />
        ))}
        <Accounts integration={integration} />
        {error ? (
          <Callout kind="error" title="That did not work">
            {error.message}
          </Callout>
        ) : null}
        {integration.state === 'planned' ? null : (
          <Group gap="sm">
            {integration.fields.length > 0 ? (
              <Button
                disabled={!isChanged || set.isPending}
                onClick={() => {
                  const settings = Object.fromEntries(
                    integration.fields.map((field) => [field.key, valueOf(field.key, field.value)]),
                  );
                  set.mutate(
                    { key: integration.key, settings },
                    {
                      onSuccess: () => {
                        setTyped({});
                      },
                    },
                  );
                }}
              >
                Save
              </Button>
            ) : null}
            {integration.isPerPerson ? (
              <Button
                kind={isMine ? 'quiet' : 'primary'}
                disabled={!isSetUp || authorize.isPending}
                onClick={() => {
                  authorize.mutate(integration.key, {
                    onSuccess: (answer) => {
                      leaveFor(answer.url);
                    },
                  });
                }}
              >
                {isMine ? 'Connect my account again' : 'Connect my account'}
              </Button>
            ) : null}
            {integration.canSync ? (
              <Button
                kind="quiet"
                disabled={!canAsk || sync.isPending}
                onClick={() => {
                  sync.mutate(integration.key);
                }}
              >
                Sync now
              </Button>
            ) : null}
            {integration.canCheck ? (
              <Button
                kind="quiet"
                disabled={!canAsk || check.isPending}
                onClick={() => {
                  check.mutate(integration.key);
                }}
              >
                Check now
              </Button>
            ) : null}
            {integration.canSync || integration.canCheck ? (
              <Button kind="quiet" onClick={onOpenLog}>
                Fetch log
              </Button>
            ) : null}
          </Group>
        )}
      </Stack>
    </Panel>
  );
}

/**
What happened when a parent came back from the system they were sent to.
*/
function CameBack({ integrations }: { integrations: readonly Integration[] }) {
  const [parameters] = useSearchParams();
  const nameOf = (key: string | null) => integrations.find((each) => each.key === key)?.name;
  const connected = nameOf(parameters.get('connected'));
  if (connected !== undefined) {
    return (
      <Callout kind="success" title={`${connected} is connected`}>
        Your account is connected, and it has been read once.
      </Callout>
    );
  }
  const failed = nameOf(parameters.get('failed'));
  if (failed !== undefined) {
    return (
      <Callout kind="error" title={`${failed} was not connected`}>
        Nothing was changed. Try connecting again; the server&apos;s log says why if it keeps
        happening.
      </Callout>
    );
  }
  return null;
}

/**
Admin, Integrations: the outside systems the dashboard reads from. Each is
declared by the module that uses it; the ones the plan names and nobody has
built yet are listed as planned.
*/
export function IntegrationsAdmin() {
  const integrations = useIntegrations();
  const [logOf, setLogOf] = useState<string>();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Integrations</Title>
        <Text tone="quiet">Outside services the dashboard reads from.</Text>
      </Stack>
      <QueryState query={integrations} errorTitle="Could not load the integrations">
        {(list) => (
          <>
            <CameBack integrations={list.integrations} />
            <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} role="list" aria-label="Integrations">
              {list.integrations.map((integration) => (
                <IntegrationCard
                  key={integration.key}
                  integration={integration}
                  onOpenLog={() => {
                    setLogOf(integration.key);
                  }}
                />
              ))}
            </SimpleGrid>
            <FetchLog
              integration={list.integrations.find((each) => each.key === logOf)}
              onClose={() => {
                setLogOf(undefined);
              }}
            />
          </>
        )}
      </QueryState>
    </Stack>
  );
}
