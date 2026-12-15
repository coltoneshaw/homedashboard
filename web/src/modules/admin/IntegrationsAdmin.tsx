import { Code, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Link, useSearchParams } from 'react-router';
import { whenWords } from '@/lib/dates';
import type { Integration, IntegrationAccount } from '@/lib/wire';
import { useAdminPeople } from '@/shared/admin';
import { useNow, useSession } from '@/shared/board';
import {
  Badge,
  Button,
  Callout,
  ConfirmDialog,
  DataTable,
  Dialog,
  Form,
  Panel,
  Text,
  TextLink,
  Title,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { stateWords } from './integrationWords';
import {
  useAuthorizeIntegration,
  useCheckIntegration,
  useDisconnectIntegration,
  useIntegrations,
  useSetIntegration,
  useSyncIntegration,
} from './useIntegrations';

/**
Where to send the browser: off the app, to the system a parent connects.
*/
function leaveFor(address: string) {
  location.assign(address);
}

/**
How an integration has been doing, in one line: when it last answered, how
long it has been failing, and when it is read next.
*/
function Health({ integration }: { integration: Integration }) {
  const { timezone } = useNow();
  const parts = [
    integration.okAt === undefined ? '' : `Last answered ${whenWords(integration.okAt, timezone)}`,
    integration.failures > 1 ? `Failed ${String(integration.failures)} times in a row` : '',
    integration.nextSyncAt === undefined
      ? ''
      : `Read next ${whenWords(integration.nextSyncAt, timezone)}`,
  ].filter((part) => part !== '');
  if (parts.length === 0) return null;
  return (
    <Text size="sm" tone="quiet">
      {parts.join(' · ')}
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
    <Stack gap="xs">
      <Text kind="label">Connected as</Text>
      <Stack gap="xs" role="list" aria-label={`Connected to ${integration.name}`}>
        {integration.accounts.map((account) => (
          <Group key={account.personId} justify="space-between" wrap="nowrap" role="listitem">
            <Stack gap={0}>
              <Group gap="xs">
                <Text kind="strong">{nameOf(account.personId)}</Text>
                <Badge tone={stateWords[account.state].tone} size="sm">
                  {stateWords[account.state].words}
                </Badge>
              </Group>
              {account.failure ? (
                <Text size="sm" tone="quiet">
                  {account.failure}
                </Text>
              ) : null}
            </Stack>
            <Button
              kind="soft-danger"
              size="compact-sm"
              onClick={() => {
                setLeaving(account);
              }}
            >
              Disconnect
            </Button>
          </Group>
        ))}
      </Stack>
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
The fields a parent sets for one integration, in a dialog of their own so
the list stays a list.
*/
function Settings({
  integration,
  isOpen,
  onClose,
}: {
  integration: Integration;
  isOpen: boolean;
  onClose: () => void;
}) {
  const set = useSetIntegration();
  const kept = Object.fromEntries(integration.fields.map((field) => [field.key, field.value]));
  const [draft = kept, setDraft] = useState<Record<string, string>>();
  const fields: readonly FormField<Record<string, string>>[] = integration.fields.map((field) => ({
    kind: 'text',
    key: field.key,
    label: field.label,
    description: field.help,
    isRequired: field.isRequired,
  }));
  const close = () => {
    setDraft(undefined);
    onClose();
  };
  return (
    <Dialog opened={isOpen} onClose={close} title={`${integration.name} settings`}>
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        onCancel={close}
        error={set.error?.message}
        isBusy={set.isPending}
        onSubmit={(settings) => {
          set.mutate({ key: integration.key, settings }, { onSuccess: close });
        }}
      />
    </Dialog>
  );
}

/**
What a parent can do with one integration. One button is the main thing to
do next: connect, set it up, or read it now.
*/
function Actions({ integration }: { integration: Integration }) {
  const check = useCheckIntegration();
  const sync = useSyncIntegration();
  const authorize = useAuthorizeIntegration();
  const session = useSession();
  const [isSetting, setIsSetting] = useState(false);
  const mine = integration.accounts.find((account) => account.personId === session.data?.personId);
  const isSetUp = integration.state !== 'needs_setup';
  const canAsk = isSetUp && integration.state !== 'needs_connecting';
  const shouldConnect = integration.isPerPerson && (mine === undefined || mine.state === 'failing');
  const shouldSet = integration.fields.some((field) => field.isRequired && field.value === '');
  const error = check.error ?? sync.error ?? authorize.error;
  return (
    <Stack gap="xs" align="flex-end">
      <Group gap="sm" justify="flex-end">
        {shouldConnect ? (
          <Button
            disabled={!isSetUp || authorize.isPending}
            onClick={() => {
              authorize.mutate(integration.key, {
                onSuccess: (answer) => {
                  leaveFor(answer.url);
                },
              });
            }}
          >
            {mine === undefined ? 'Connect my account' : 'Connect my account again'}
          </Button>
        ) : null}
        {integration.fields.length > 0 ? (
          <Button
            kind={shouldSet ? 'primary' : 'quiet'}
            onClick={() => {
              setIsSetting(true);
            }}
          >
            Settings
          </Button>
        ) : null}
        {integration.canSync ? (
          <Button
            kind={shouldConnect || shouldSet ? 'quiet' : 'primary'}
            disabled={!canAsk}
            loading={sync.isPending}
            onClick={() => {
              sync.mutate(integration.key);
            }}
          >
            Sync now
          </Button>
        ) : null}
        {integration.canCheck && !integration.canSync ? (
          <Button
            kind="quiet"
            disabled={!canAsk}
            loading={check.isPending}
            onClick={() => {
              check.mutate(integration.key);
            }}
          >
            Check now
          </Button>
        ) : null}
        <TextLink component={Link} to={`/admin/logs?integration=${integration.key}`} size="sm">
          Logs
        </TextLink>
      </Group>
      {error ? (
        <Text size="sm" tone="attention" role="alert">
          {error.message}
        </Text>
      ) : null}
      <Settings
        integration={integration}
        isOpen={isSetting}
        onClose={() => {
          setIsSetting(false);
        }}
      />
    </Stack>
  );
}

/**
One outside system a module has built: what it brings, how it is doing,
what it still needs, who has connected, and what to do next.
*/
function IntegrationRow({ integration }: { integration: Integration }) {
  const state = stateWords[integration.state];
  return (
    <Panel kind="outlined" p="lg" role="listitem" aria-label={integration.name}>
      <Stack gap="md">
        <Group justify="space-between" align="flex-start" gap="lg">
          <Stack gap={4} flex={1} miw={240}>
            <Group gap="sm">
              <Title order={3} size="h4">
                {integration.name}
              </Title>
              <Badge tone={state.tone}>{state.words}</Badge>
            </Group>
            <Text tone="quiet">{integration.detail}</Text>
            <Health integration={integration} />
          </Stack>
          <Actions integration={integration} />
        </Group>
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
        <Accounts integration={integration} />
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
Admin, Integrations: the outside systems the dashboard reads from. The ones
a module has built come first, each with what to do next; the ones the plan
names and nobody has built yet are a short list underneath.
*/
export function IntegrationsAdmin() {
  const integrations = useIntegrations();
  return (
    <Stack gap="md">
      <Group justify="space-between" align="flex-end">
        <Stack gap={0}>
          <Title order={2}>Integrations</Title>
          <Text tone="quiet">Outside services the dashboard reads from.</Text>
        </Stack>
        <TextLink component={Link} to="/admin/logs">
          See everything that was fetched
        </TextLink>
      </Group>
      <QueryState query={integrations} errorTitle="Could not load the integrations">
        {(list) => {
          const built = list.integrations.filter((each) => each.state !== 'planned');
          const planned = list.integrations.filter((each) => each.state === 'planned');
          return (
            <>
              <CameBack integrations={list.integrations} />
              <Stack gap="md" role="list" aria-label="Integrations">
                {built.map((integration) => (
                  <IntegrationRow key={integration.key} integration={integration} />
                ))}
              </Stack>
              {planned.length > 0 ? (
                <Stack gap="xs">
                  <Title order={3} size="h4">
                    Planned
                  </Title>
                  <DataTable<Integration>
                    rows={planned}
                    rowKey={(integration) => integration.key}
                    minWidth={480}
                    isPlain
                    columns={[
                      { header: 'Service', cell: (each) => each.name, isRowHeader: true },
                      { header: 'What it will bring', cell: (each) => each.detail },
                    ]}
                  />
                </Stack>
              ) : null}
            </>
          );
        }}
      </QueryState>
    </Stack>
  );
}
