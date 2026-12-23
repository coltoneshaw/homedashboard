import { Code, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { Link, useSearchParams } from 'react-router';
import { whenWords } from '@/lib/dates';
import type { Integration, IntegrationAccount, IntegrationHeld } from '@/lib/wire';
import { useAdminPeople } from '@/shared/admin';
import { useFamily, useNow, useRegistry, useSession } from '@/shared/board';
import {
  Badge,
  Button,
  Callout,
  ConfirmDialog,
  DataTable,
  Dialog,
  Expander,
  Form,
  Panel,
  SidePanel,
  Text,
  TextLink,
  Title,
  WhoDialog,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { ClearedKeys, IntegrationSecrets } from './IntegrationSecrets';
import { stateWords } from './integrationWords';
import {
  useAuthorizeIntegration,
  useCheckIntegration,
  useDisconnectIntegration,
  useIntegrationChoices,
  useIntegrationHeld,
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
What is inside one thing an integration has brought in, beside the page: a
calendar's events.
*/
function Held({
  integration,
  held,
  onClose,
}: {
  integration: Integration;
  held: IntegrationHeld | undefined;
  onClose: () => void;
}) {
  const inside = useIntegrationHeld(integration.key, held?.id);
  return (
    <SidePanel opened={held !== undefined} onClose={onClose} title={held?.name ?? ''} name="held">
      <QueryState query={inside} errorTitle="Could not load it">
        {(list) => (
          <DataTable<IntegrationHeld>
            rows={list.items}
            rowKey={(item) => item.id}
            isDense
            minWidth={320}
            empty="Nothing from today on."
            columns={[
              { header: 'What', cell: (item) => item.name, isRowHeader: true },
              { header: 'When', cell: (item) => item.detail },
            ]}
          />
        )}
      </QueryState>
    </SidePanel>
  );
}

/**
What an integration has brought in, folded away under its name: each
calendar with how much of it is kept and when it was last read. A row opens
what is inside it.
*/
function Holds({ integration }: { integration: Integration }) {
  const { timezone } = useNow();
  const [opened, setOpened] = useState<IntegrationHeld>();
  if (integration.holds.length === 0) return null;
  return (
    <Expander label={integration.holdsLabel} count={integration.holds.length}>
      <DataTable<IntegrationHeld>
        rows={integration.holds}
        rowKey={(held) => held.id}
        isDense
        minWidth={420}
        {...(integration.canOpenHolds && { onOpen: setOpened, openKey: opened?.id })}
        columns={[
          { header: 'Name', cell: (held) => held.name, isRowHeader: true },
          { header: 'Kept', cell: (held) => held.detail },
          {
            header: 'Last read',
            cell: (held) => (held.syncedAt === undefined ? '' : whenWords(held.syncedAt, timezone)),
          },
        ]}
      />
      <Held
        integration={integration}
        held={opened}
        onClose={() => {
          setOpened(undefined);
        }}
      />
    </Expander>
  );
}

/**
The family's accounts that are connected: whose profile each is, which
account it turned out to be, how it is doing, and a way to forget it.
*/
function Accounts({
  integration,
  onConnect,
  isConnecting,
}: {
  integration: Integration;
  onConnect: (personId: number) => void;
  isConnecting: boolean;
}) {
  const people = useAdminPeople();
  const disconnect = useDisconnectIntegration();
  const [leaving, setLeaving] = useState<IntegrationAccount>();
  if (integration.accounts.length === 0) return null;
  const nameOf = (personId: number) =>
    people.find((person) => person.id === String(personId))?.name ?? 'Someone';
  return (
    <Stack gap="xs">
      <Text kind="label">Connected accounts</Text>
      <Stack gap="xs" role="list" aria-label={`Connected to ${integration.name}`}>
        {integration.accounts.map((account) => (
          <Group key={account.personId} justify="space-between" wrap="nowrap" role="listitem">
            <Stack gap={0}>
              <Group gap="xs">
                <Text kind="strong">{nameOf(account.personId)}</Text>
                {account.label ? <Text tone="quiet">{account.label}</Text> : null}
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
            <Group gap="xs" wrap="nowrap">
              {account.state === 'failing' ? (
                <Button
                  kind="soft"
                  size="compact-sm"
                  aria-label={`Connect ${nameOf(account.personId)} again`}
                  loading={isConnecting}
                  onClick={() => {
                    onConnect(account.personId);
                  }}
                >
                  Connect again
                </Button>
              ) : null}
              <Button
                kind="soft-danger"
                size="compact-sm"
                aria-label={`Disconnect ${nameOf(account.personId)}`}
                onClick={() => {
                  setLeaving(account);
                }}
              >
                Disconnect
              </Button>
            </Group>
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
        {integration.name} stops being read as them. They can be connected again at any time.
      </ConfirmDialog>
    </Stack>
  );
}

/**
The fields a parent sets for one integration, in a dialog of their own so
the list stays a list. A field that is a choice asks the service for its
list while the dialog is open; until that answers it offers what is set now.
*/
function Settings({
  integration,
  isOpen,
  onClose,
  onCleared,
}: {
  integration: Integration;
  isOpen: boolean;
  onClose: () => void;
  onCleared: (labels: string[]) => void;
}) {
  const set = useSetIntegration();
  const chosen = integration.fields.find((field) => field.kind === 'choice');
  const choices = useIntegrationChoices(integration.key, isOpen ? chosen?.key : undefined);
  const kept = Object.fromEntries(integration.fields.map((field) => [field.key, field.value]));
  const [draft = kept, setDraft] = useState<Record<string, string>>();
  const fields: readonly FormField<Record<string, string>>[] = integration.fields.map((field) =>
    field.kind === 'choice'
      ? {
          kind: 'select',
          key: field.key,
          label: field.label,
          options: choices.data?.choices ?? [{ value: field.value, label: field.value }],
        }
      : {
          kind: 'text',
          key: field.key,
          label: field.label,
          description: field.help,
          isRequired: field.isRequired,
        },
  );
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
        error={set.error?.message ?? choices.error?.message}
        isBusy={set.isPending}
        onSubmit={(settings) => {
          set.mutate(
            { key: integration.key, settings },
            {
              onSuccess: (answer) => {
                const gone = answer.secretsCleared ?? [];
                onCleared(
                  answer.secrets
                    .filter((secret) => gone.includes(secret.name))
                    .map((secret) => secret.label),
                );
                close();
              },
            },
          );
        }}
      >
        {chosen ? (
          <Text size="sm" tone="quiet">
            {chosen.help}
          </Text>
        ) : null}
      </Form>
    </Dialog>
  );
}

/**
What a parent can do with one integration. One button is the main thing to
do next: connect an account, set it up, or read it now.
*/
function Actions({
  integration,
  onConnect,
  isConnecting,
  error,
}: {
  integration: Integration;
  onConnect: (personId?: number) => void;
  isConnecting: boolean;
  error: string | undefined;
}) {
  const check = useCheckIntegration();
  // Where its module is set up, when the module has an Admin page.
  const section = useRegistry().modules.find((each) => each.id === integration.module)?.admin?.[0];
  const sync = useSyncIntegration();
  const family = useFamily();
  const isSetUp = integration.state !== 'needs_setup';
  const canAsk = isSetUp && integration.state !== 'needs_connecting';
  const isUnconnected = integration.accounts.length === 0;
  // The household's one connection is made once. A system each person
  // connects can always take another, until everyone has one.
  const canAdd =
    integration.isPerPerson &&
    (integration.isShared
      ? isUnconnected
      : family.people.some((person) =>
          integration.accounts.every((account) => account.personId !== person.id),
        ));
  const shouldSet = integration.fields.some((field) => field.isRequired && field.value === '');
  const said = error ?? check.error?.message ?? sync.error?.message;
  return (
    <Stack gap="xs" align="flex-end">
      <Group gap="sm" justify="flex-end">
        {canAdd ? (
          <Button
            kind={isUnconnected ? 'primary' : 'quiet'}
            disabled={!isSetUp}
            loading={isConnecting}
            onClick={() => {
              onConnect();
            }}
          >
            {isUnconnected ? 'Connect an account' : 'Connect another account'}
          </Button>
        ) : null}
        {integration.canSync ? (
          <Button
            kind={isUnconnected || shouldSet ? 'quiet' : 'primary'}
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
        {section ? (
          <TextLink component={Link} to={`/admin/${section.path}`} size="sm">
            {section.label}
          </TextLink>
        ) : null}
        <TextLink component={Link} to={`/admin/logs?about=${integration.key}`} size="sm">
          Logs
        </TextLink>
      </Group>
      {said ? (
        <Text size="sm" tone="attention" role="alert">
          {said}
        </Text>
      ) : null}
    </Stack>
  );
}

/**
Where an integration is pointed: the address as it is set, with the button
that opens its settings. A change of address that forgot typed keys says so.
*/
function Address({ integration }: { integration: Integration }) {
  const [isSetting, setIsSetting] = useState(false);
  const [cleared, setCleared] = useState<string[]>([]);
  if (integration.fields.length === 0) return null;
  const shown = integration.fields.map((field) => field.value).filter((value) => value !== '');
  const shouldSet = integration.fields.some((field) => field.isRequired && field.value === '');
  return (
    <Stack gap="xs">
      <Group justify="space-between" wrap="nowrap" gap="md">
        <Stack gap={0} miw={0}>
          <Text kind="label">Address</Text>
          <Text style={{ overflowWrap: 'anywhere' }}>
            {shown.length === 0 ? 'No address yet' : shown.join(' · ')}
          </Text>
        </Stack>
        <Button
          kind={shouldSet ? 'primary' : 'quiet'}
          onClick={() => {
            setCleared([]);
            setIsSetting(true);
          }}
        >
          Settings
        </Button>
      </Group>
      <ClearedKeys labels={cleared} />
      <Settings
        integration={integration}
        isOpen={isSetting}
        onClose={() => {
          setIsSetting(false);
        }}
        onCleared={setCleared}
      />
    </Stack>
  );
}

/**
One outside system a module has built: what it brings, how it is doing,
what it still needs, whose accounts are connected, and what to do next.
Connecting asks whose profile the account is for, then sends the browser to
the service, where that person signs in.
*/
function IntegrationRow({ integration }: { integration: Integration }) {
  const state = stateWords[integration.state];
  const authorize = useAuthorizeIntegration();
  const session = useSession();
  const family = useFamily();
  const [isAsking, setIsAsking] = useState(false);
  const connect = (personId: number) => {
    if (authorize.isPending) return;
    authorize.mutate(
      { key: integration.key, personId },
      {
        onSuccess: (answer) => {
          leaveFor(answer.url);
        },
      },
    );
  };
  const begin = (personId?: number) => {
    // The household's connection is made by whoever is asking; a person's
    // own is made for whoever is picked.
    const whose = personId ?? (integration.isShared ? session.data?.personId : undefined);
    if (whose === undefined) setIsAsking(true);
    else connect(whose);
  };
  const unconnected = family.people.filter((person) =>
    integration.accounts.every((account) => account.personId !== person.id),
  );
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
          <Actions
            integration={integration}
            onConnect={begin}
            isConnecting={authorize.isPending}
            error={authorize.error?.message}
          />
        </Group>
        {integration.failure ? (
          <Callout kind="error" title="The last try failed">
            {integration.failure}
          </Callout>
        ) : null}
        <Address integration={integration} />
        <IntegrationSecrets integration={integration} />
        {integration.missingEnv.length > 0 ? (
          <Callout kind="info" title="The server needs starting with">
            <Stack gap={4}>
              {integration.missingEnv.map((name) => (
                <Code key={name}>{name}</Code>
              ))}
              {integration.secrets.some((secret) => secret.canType) ? (
                <Text size="sm" tone="quiet">
                  Or type it under Keys.
                </Text>
              ) : null}
            </Stack>
          </Callout>
        ) : null}
        <Accounts integration={integration} onConnect={begin} isConnecting={authorize.isPending} />
        <Holds integration={integration} />
      </Stack>
      <WhoDialog
        opened={isAsking}
        title={`Whose ${integration.name} account is it?`}
        people={unconnected}
        onPick={connect}
        onClose={() => {
          setIsAsking(false);
        }}
      />
    </Panel>
  );
}

/**
What happened when a parent came back from the system they were sent to.
*/
function CameBack({ integrations }: { integrations: readonly Integration[] }) {
  const [parameters] = useSearchParams();
  const integration = integrations.find((each) => each.key === parameters.get('integration'));
  if (integration === undefined) {
    return null;
  }
  const name = integration.name;
  const answers: Record<string, { kind: 'success' | 'attention' | 'error'; title: string }> = {
    done: { kind: 'success', title: `${name} is connected.` },
    denied: { kind: 'attention', title: `Not connected. It was declined at ${name}.` },
    expired: { kind: 'attention', title: 'That took too long. Connect again.' },
    failed: { kind: 'error', title: 'Could not connect. Try again.' },
  };
  const answer = answers[parameters.get('connect') ?? ''];
  return answer === undefined ? null : <Callout kind={answer.kind} title={answer.title} />;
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
      <Stack gap={0}>
        <Title order={2}>Integrations</Title>
        <Text tone="quiet">Outside services the dashboard reads from.</Text>
      </Stack>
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
