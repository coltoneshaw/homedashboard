import { Group, Stack } from '@mantine/core';
import { IconCopy } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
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
  Expander,
  Icon,
  Panel,
  SidePanel,
  Text,
  TextLink,
  Title,
  WhoDialog,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useCopy } from '@/shared/ui/useCopy';
import { AlbumPick } from './AlbumPick';
import { IntegrationSetup } from './IntegrationSetup';
import { ClearedKeys } from './ClearedKeys';
import { NeedsChoice } from './NeedsChoice';
import {
  cannotConnectWords,
  connectWords,
  missingWords,
  stateWords,
  testWords,
  toDoAfter,
} from './integrationWords';
import {
  useAuthorizeIntegration,
  useCheckIntegration,
  useDisconnectIntegration,
  useIntegrationHeld,
  useIntegrations,
  useSyncIntegration,
  useTestIntegration,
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
  canConnect,
}: {
  integration: Integration;
  onConnect: (personId: number) => void;
  isConnecting: boolean;
  canConnect: boolean;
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
              {canConnect && account.state === 'failing' ? (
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
What a parent can do with one integration. One button is the main thing to
do next: connect an account, set it up, or read it now.
*/
function Actions({
  integration,
  onConnect,
  isConnecting,
  canConnect,
  error,
  onCleared,
  onSaved,
  onOpened,
  test,
}: {
  integration: Integration;
  onConnect: (personId?: number) => void;
  isConnecting: boolean;
  canConnect: boolean;
  error: string | undefined;
  onCleared: (labels: string[]) => void;
  onSaved: (isCheckNeeded: boolean) => void;
  onOpened: () => void;
  test: ReturnType<typeof useTestIntegration>;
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
  const said = error ?? check.error?.message ?? sync.error?.message ?? test.error?.message;
  const found = test.data === undefined ? undefined : testWords(test.data.state, test.data.missing);
  return (
    <Stack gap="xs" align="flex-end">
      <Group gap="sm" justify="flex-end">
        {integration.fields.length > 0 || integration.secrets.length > 0 ? (
          <IntegrationSetup
            integration={integration}
            onCleared={onCleared}
            onSaved={onSaved}
            onOpened={onOpened}
          />
        ) : null}
        {canAdd && canConnect ? (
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
        {integration.state === 'planned' ? null : (
          <Button
            kind="quiet"
            loading={test.isPending}
            onClick={() => {
              test.mutate(integration.key);
            }}
          >
            Test
          </Button>
        )}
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
      {found && !test.isPending && found.tone !== 'error' ? (
        <Text size="sm" tone={found.tone === 'success' ? 'quiet' : 'attention'} role="status">
          {found.words}
        </Text>
      ) : null}
    </Stack>
  );
}

/**
Connecting an account at another system: the address to register there, and
what to set first when connecting cannot work yet.
*/
function SignIn({ integration }: { integration: Integration }) {
  const oauth = integration.oauth;
  const { isCopied, copy } = useCopy(oauth?.redirectUrl ?? '');
  if (oauth === undefined) return null;
  return (
    <Stack gap="xs">
      {oauth.redirectUrl ? (
        <Group justify="space-between" wrap="nowrap" gap="md">
          <Stack gap={0} miw={0}>
            <Text kind="label">Redirect address</Text>
            <Text style={{ overflowWrap: 'anywhere' }}>{oauth.redirectUrl}</Text>
          </Stack>
          <Group gap="xs" wrap="nowrap">
            <Text size="sm" role="status" tone="quiet">
              {isCopied ? 'Copied' : ''}
            </Text>
            <Button
              kind="quiet"
              leftSection={<Icon of={IconCopy} />}
              aria-label={`Copy the ${integration.name} redirect address`}
              onClick={() => {
                void copy();
              }}
            >
              Copy
            </Button>
          </Group>
        </Group>
      ) : null}
      {!oauth.canConnect && oauth.cannotConnectBecause ? (
        <Callout kind="attention" title="Cannot connect yet">
          {cannotConnectWords[oauth.cannotConnectBecause]}
        </Callout>
      ) : null}
    </Stack>
  );
}

/**
One outside system a module has built: what it brings, how it is doing,
what it still needs, whose accounts are connected, and what to do next.
Connecting asks whose profile the account is for, then sends the browser to
the service, where that person signs in.
*/
function IntegrationRow({
  integration,
  cameBack,
}: {
  integration: Integration;
  cameBack: keyof typeof connectWords | undefined;
}) {
  const state = stateWords[integration.state];
  const authorize = useAuthorizeIntegration();
  const session = useSession();
  const family = useFamily();
  const [isAsking, setIsAsking] = useState(false);
  const [cleared, setCleared] = useState<string[]>([]);
  const test = useTestIntegration();
  // The state when a save finished: the card says Saved. while it still holds.
  const [savedAt, setSavedAt] = useState<Integration['state']>();
  const canConnect = integration.oauth?.canConnect ?? true;
  // The address can be typed by anyone: Connected. shows only when the server
  // says so too. The failures may stay from the address.
  const doesServerAgree = integration.state === 'connected' && integration.accounts.length > 0;
  const back =
    cameBack === undefined || (cameBack === 'done' && !doesServerAgree)
      ? undefined
      : connectWords[cameBack];
  // A new key or address is tried at once, so the card never waits on a press
  // of Test to say whether it works. The one place the screen asks for that:
  // it goes when the server's answer to the save carries the fresh state.
  // Saved. goes as soon as the state moves, or when the dialog opens again.
  if (savedAt !== undefined && savedAt !== integration.state) setSavedAt(undefined);
  const afterSave = (isCheckNeeded: boolean) => {
    setSavedAt(integration.state);
    if (isCheckNeeded) test.mutate(integration.key);
  };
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
              <Badge tone={test.isPending ? 'plain' : state.tone}>
                {test.isPending ? 'Checking...' : state.words}
              </Badge>
            </Group>
            <Text tone="quiet">{integration.detail}</Text>
            <Health integration={integration} />
            {savedAt === integration.state && !test.isPending ? (
              <Text size="sm" tone="quiet" role="status">
                Saved.
              </Text>
            ) : null}
            {integration.state === 'needs_setup' && missingWords(integration) !== '' ? (
              <Text size="sm" tone="attention">
                {missingWords(integration)}
              </Text>
            ) : null}
            {integration.secrets
              .filter((secret) => secret.failure)
              .map((secret) => (
                <Text key={secret.name} size="sm" tone="attention">
                  {secret.label}: {secret.failure}
                </Text>
              ))}
            {integration.setupHint ? (
              <Text size="sm" tone="attention">
                {integration.setupHint}
              </Text>
            ) : null}
          </Stack>
          <Actions
            integration={integration}
            onConnect={begin}
            isConnecting={authorize.isPending}
            canConnect={canConnect}
            onCleared={setCleared}
            onSaved={afterSave}
            onOpened={() => {
              setSavedAt(undefined);
            }}
            test={test}
            error={authorize.error?.message}
          />
        </Group>
        {back ? <Callout kind={back.kind} title={back.title} /> : null}
        <NeedsChoice integration={integration} />
        {integration.key === 'immich' ? <AlbumPick integration={integration} /> : null}
        {integration.failure ? (
          <Callout kind="error" title="The last try failed">
            {integration.failureKind
              ? toDoAfter(integration.failureKind, integration.failureMissing)
              : integration.failure}
          </Callout>
        ) : null}
        <SignIn integration={integration} />
        <ClearedKeys labels={cleared} />
        <Accounts
          integration={integration}
          onConnect={begin}
          isConnecting={authorize.isPending}
          canConnect={canConnect}
        />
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
How connecting ended, read once from where the browser landed, with the
address cleaned so a reload does not say it again.
*/
function useCameBack() {
  const [parameters, setParameters] = useSearchParams();
  const [back] = useState(() => {
    const connect = parameters.get('connect') ?? '';
    const key = parameters.get('integration');
    const outcome = (Object.keys(connectWords) as (keyof typeof connectWords)[]).find(
      (each) => each === connect,
    );
    return key === null || outcome === undefined ? undefined : { key, connect: outcome };
  });
  useEffect(() => {
    if (!parameters.has('connect') && !parameters.has('integration')) return;
    const next = new URLSearchParams(parameters);
    next.delete('connect');
    next.delete('integration');
    setParameters(next, { replace: true });
  }, [parameters, setParameters]);
  return back;
}

/**
Admin, Integrations: the outside systems the dashboard reads from. The ones
a module has built come first, each with what to do next; the ones the plan
names and nobody has built yet are a short list underneath.
*/
export function IntegrationsAdmin() {
  const integrations = useIntegrations();
  const back = useCameBack();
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
              <Stack gap="md" role="list" aria-label="Integrations">
                {built.map((integration) => (
                  <IntegrationRow
                    key={integration.key}
                    integration={integration}
                    cameBack={back?.key === integration.key ? back.connect : undefined}
                  />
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
