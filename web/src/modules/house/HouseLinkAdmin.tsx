import { Group, SimpleGrid, Stack } from '@mantine/core';
import { IconCopy } from '@tabler/icons-react';
import { useState } from 'react';
import type { ComponentProps } from 'react';
import { dayOf, whenWords } from '@/lib/dates';
import type { HouseLinkStatus } from '@/lib/wire';
import { SectionHeader } from '@/shared/admin';
import { useNow } from '@/shared/board';
import { Badge, Button, Callout, ConfirmDialog, Icon, Panel, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useCopy } from '@/shared/ui/useCopy';
import {
  linkStateOf,
  useHouseLinkStatus,
  useMakeLinkToken,
  useRevokeLinkToken,
} from './useHouseLink';
import type { LinkState } from './useHouseLink';

type BadgeTone = NonNullable<ComponentProps<typeof Badge<'div'>>['tone']>;

const badges: Record<LinkState, { words: string; tone: BadgeTone }> = {
  none: { words: 'Not connected', tone: 'plain' },
  made: { words: 'Not connected', tone: 'plain' },
  linked: { words: 'Connected', tone: 'good' },
  'turned-away': { words: 'Connected', tone: 'good' },
  down: { words: 'Down', tone: 'attention' },
  refused: { words: 'Refused', tone: 'urgent' },
};

const steps = [
  'Make a token.',
  'In Home Assistant, add Home dashboard.',
  'Type the wall address and the token.',
];

function Steps({ from }: { from: number }) {
  return (
    <SimpleGrid cols={{ base: 1, lg: 3 }} spacing="lg" verticalSpacing="xs">
      {steps.slice(from - 1).map((step, index) => (
        <Group key={step} gap="xs" wrap="nowrap" align="baseline">
          <Text kind="strong">{from + index}.</Text>
          <Text>{step}</Text>
        </Group>
      ))}
    </SimpleGrid>
  );
}

function CopyLine({ label, value, isCode }: { label: string; value: string; isCode?: boolean }) {
  const { isCopied, copy } = useCopy(value);
  return (
    <Group justify="space-between" wrap="nowrap" gap="md">
      <Stack gap={2} miw={0}>
        <Text kind="label">{label}</Text>
        <Text kind={isCode ? 'code' : 'body'} style={{ overflowWrap: 'anywhere' }}>
          {value}
        </Text>
      </Stack>
      <Button
        kind="quiet"
        size="lg"
        leftSection={<Icon of={IconCopy} />}
        aria-label={`Copy the ${label.toLowerCase()}`}
        onClick={() => {
          void copy();
        }}
      >
        {isCopied ? 'Copied' : 'Copy'}
      </Button>
    </Group>
  );
}

function Fact({ name, value }: { name: string; value: string }) {
  return (
    <Stack gap={2} miw={0}>
      <Text tone="quiet">{name}</Text>
      <Text kind="strong" size="lg">
        {value}
      </Text>
    </Stack>
  );
}

function Seen({ facts }: { facts: { name: string; value: string | undefined }[] }) {
  return (
    <SimpleGrid cols={{ base: 2, sm: 3, lg: 5 }} spacing="lg" verticalSpacing="md">
      {facts.flatMap((fact) =>
        fact.value === undefined
          ? []
          : [<Fact key={fact.name} name={fact.name} value={fact.value} />],
      )}
    </SimpleGrid>
  );
}

function useWhen() {
  const now = useNow();
  return (instant: string | undefined) => {
    if (instant === undefined) return undefined;
    const words = whenWords(instant, now.timezone);
    return dayOf(instant, now.timezone) === now.today
      ? `Today, ${words.slice(words.indexOf(',') + 2)}`
      : words;
  };
}

function Link({
  status,
  state,
  secret,
  wallAddress,
}: {
  status: HouseLinkStatus;
  state: LinkState;
  secret: string | undefined;
  wallAddress: string;
}) {
  const when = useWhen();
  const badge = badges[state];
  const seen = [
    { name: 'From', value: status.address },
    { name: 'Integration', value: status.integrationVersion },
    { name: 'Home Assistant', value: status.homeAssistantVersion },
  ];
  const refusal = status.refusal;
  return (
    <Panel kind="outlined" p="lg">
      <Stack gap="md">
        <Group gap="sm">
          <Title order={3} size="h4">
            Link
          </Title>
          <Badge tone={badge.tone}>{badge.words}</Badge>
        </Group>
        {state === 'none' ? <Steps from={1} /> : null}
        {state === 'made' ? <Text kind="strong">Waiting for Home Assistant</Text> : null}
        {state === 'made' && secret ? (
          <Stack gap="xs">
            <CopyLine label="Token" value={secret} isCode />
            <Text size="sm" tone="attention">
              Shown once.
            </Text>
            <CopyLine label="Wall address" value={wallAddress} />
          </Stack>
        ) : null}
        {state === 'made' ? <Steps from={2} /> : null}
        {state === 'linked' || state === 'turned-away' ? (
          <Seen
            facts={[
              { name: 'Since', value: when(status.connectedSince) },
              ...seen,
              { name: 'Things', value: String(status.things) },
            ]}
          />
        ) : null}
        {state === 'turned-away' && refusal ? (
          <Callout kind="attention" title="Another Home Assistant tried to link">
            {refusal.sentence}
          </Callout>
        ) : null}
        {state === 'down' ? (
          <>
            <Seen facts={[{ name: 'Down since', value: when(status.downSince) }, ...seen]} />
            <Text tone="quiet">House shows every thing as unreachable.</Text>
          </>
        ) : null}
        {state === 'refused' && refusal ? (
          <>
            <Callout kind="error" title={refusal.sentence} />
            <Seen facts={[{ name: 'Tried', value: when(refusal.at) }, ...seen]} />
          </>
        ) : null}
      </Stack>
    </Panel>
  );
}

function Token({
  status,
  isSecretShown,
  wallAddress,
  onMake,
  onRevoke,
}: {
  status: HouseLinkStatus;
  isSecretShown: boolean;
  wallAddress: string;
  onMake: () => void;
  onRevoke: () => void;
}) {
  const when = useWhen();
  const [asking, setAsking] = useState<'new' | 'revoke'>();
  const token = status.token;
  return (
    <Panel kind="outlined" p="lg">
      <Stack gap="md">
        <Title order={3} size="h4">
          Token
        </Title>
        <SimpleGrid cols={{ base: 1, sm: 2, lg: token ? 4 : 2 }} spacing="lg" verticalSpacing="md">
          {isSecretShown ? null : <CopyLine label="Wall address" value={wallAddress} />}
          {token ? (
            <>
              <Fact
                name="Made"
                value={`${when(token.createdAt) ?? ''}${token.createdBy ? ` by ${token.createdBy}` : ''}`}
              />
              <Fact name="Last used" value={when(token.lastUsedAt) ?? 'Never'} />
              <Group gap="sm" grow align="end">
                <Button
                  kind="quiet"
                  size="lg"
                  onClick={() => {
                    setAsking('new');
                  }}
                >
                  New token
                </Button>
                <Button
                  kind="soft-danger"
                  size="lg"
                  onClick={() => {
                    setAsking('revoke');
                  }}
                >
                  Revoke
                </Button>
              </Group>
            </>
          ) : (
            <Group justify="flex-end" align="end">
              <Button size="lg" onClick={onMake}>
                Make a token
              </Button>
            </Group>
          )}
        </SimpleGrid>
      </Stack>
      <ConfirmDialog
        opened={asking === 'new'}
        title="Make a new token?"
        confirmLabel="Make a new token"
        kind="primary"
        onConfirm={() => {
          setAsking(undefined);
          onMake();
        }}
        onClose={() => {
          setAsking(undefined);
        }}
      >
        Home Assistant disconnects until it has the new one.
      </ConfirmDialog>
      <ConfirmDialog
        opened={asking === 'revoke'}
        title="Revoke the token?"
        confirmLabel="Revoke"
        onConfirm={() => {
          setAsking(undefined);
          onRevoke();
        }}
        onClose={() => {
          setAsking(undefined);
        }}
      >
        Home Assistant disconnects now.
      </ConfirmDialog>
    </Panel>
  );
}

/**
Admin, Home Assistant: the link Home Assistant opens to the wall, and the
one token it opens it with. Nothing of Home Assistant is typed here.
*/
export function HouseLinkAdmin() {
  const status = useHouseLinkStatus();
  const { make, secret, hide } = useMakeLinkToken();
  const revoke = useRevokeLinkToken();
  const wallAddress = location.origin;
  return (
    <Stack gap="md">
      <SectionHeader title="Home Assistant" />
      <QueryState query={status}>
        {(current) => {
          const state = linkStateOf(current, secret !== undefined);
          return (
            <>
              <Link status={current} state={state} secret={secret} wallAddress={wallAddress} />
              <Token
                status={current}
                isSecretShown={secret !== undefined}
                wallAddress={wallAddress}
                onMake={() => {
                  make.mutate();
                }}
                onRevoke={() => {
                  hide();
                  revoke.mutate();
                }}
              />
            </>
          );
        }}
      </QueryState>
    </Stack>
  );
}
