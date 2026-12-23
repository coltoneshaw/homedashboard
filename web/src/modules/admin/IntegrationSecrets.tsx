import { Stack } from '@mantine/core';
import { useState } from 'react';
import { dayOf, shortDay } from '@/lib/dates';
import type { Integration, IntegrationSecret } from '@/lib/wire';
import { useFamily, useNow } from '@/shared/board';
import { Button, Callout, ConfirmDialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { environmentWords, isSealKeyMissing, noTypingWords } from './integrationWords';
import { useClearSecret, useTypeSecret } from './useIntegrations';

// What the server takes for one key.
const KEY_LIMIT = 4096;

interface KeyDraft {
  value: string;
}

/**
Where one key stands, in plain words. A key that no longer opens says so in
the server's sentence.
*/
function stateOf(
  secret: IntegrationSecret,
  timezone: string,
  nameOf: (personId: number) => string | undefined,
): string {
  if (secret.failure) return secret.failure;
  if (secret.source === 'environment') return environmentWords;
  if (secret.source === 'typed' && secret.isSet) {
    const when = secret.setAt === undefined ? '' : ` ${shortDay(dayOf(secret.setAt, timezone))}`;
    const who = secret.setBy === undefined ? undefined : nameOf(secret.setBy);
    return `Set${when}${who ? ` by ${who}` : ''}`;
  }
  return 'Not set';
}

/**
One key of one system: where it stands, what to get, a field to type it in
and a way to clear it. The value is write-only: it lives in the field until
Save, goes to the server once and is gone; no screen, query, mutation or message
holds it again.
*/
function SecretRow({
  integration,
  secret,
}: {
  integration: Integration;
  secret: IntegrationSecret;
}) {
  const { timezone } = useNow();
  const family = useFamily();
  const type = useTypeSecret();
  const clear = useClearSecret();
  const [draft, setDraft] = useState<KeyDraft>({ value: '' });
  const [refusal, setRefusal] = useState<string>();
  const [isClearing, setIsClearing] = useState(false);
  const isOff = !secret.canType;
  const fields: readonly FormField<KeyDraft>[] = [
    {
      kind: 'secret',
      key: 'value',
      label: secret.label,
      isKey: true,
      maxLength: KEY_LIMIT,
      isRequired: true,
      isDisabled: isOff,
    },
  ];
  const state = stateOf(
    secret,
    timezone,
    (personId) => family.people.find((person) => person.id === personId)?.name,
  );
  return (
    <Stack gap="xs" role="group" aria-label={secret.label}>
      <Text size="sm" tone={secret.failure ? 'attention' : 'quiet'}>
        {state}
      </Text>
      {secret.help ? (
        <Text size="sm" tone="quiet">
          {secret.help}
        </Text>
      ) : null}
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        isDisabled={isOff}
        isBusy={type.isPending}
        error={refusal}
        onSubmit={({ value }) => {
          setRefusal(undefined);
          type.mutate(
            { key: integration.key, name: secret.name, value },
            {
              onError: (error) => {
                setRefusal(error.message);
              },
              // Let go of the finished write, so with gcTime 0 it leaves the cache.
              onSettled: () => {
                type.reset();
              },
            },
          );
          setDraft({ value: '' });
        }}
        {...(secret.source === 'typed' && {
          footStart: (
            <Button
              kind="soft-danger"
              onClick={() => {
                setIsClearing(true);
              }}
            >
              Clear
            </Button>
          ),
        })}
      />
      <ConfirmDialog
        opened={isClearing}
        title={`Clear the ${secret.label}?`}
        confirmLabel="Clear"
        onClose={() => {
          setIsClearing(false);
        }}
        onConfirm={() => clear.mutateAsync({ key: integration.key, name: secret.name })}
      >
        {integration.name} stops using it until it is typed again.
      </ConfirmDialog>
    </Stack>
  );
}

/**
The keys a system needs, one row each, under the address. Every system
declares its own; this part names none of them.
*/
export function IntegrationSecrets({ integration }: { integration: Integration }) {
  if (integration.secrets.length === 0) return null;
  return (
    <Stack gap="sm" role="group" aria-label={`Keys for ${integration.name}`}>
      <Text kind="label">Keys</Text>
      {integration.secrets.some((secret) => isSealKeyMissing(secret)) ? (
        <Text size="sm" tone="quiet">
          {noTypingWords}
        </Text>
      ) : null}
      {integration.secrets.map((secret) => (
        <SecretRow key={secret.name} integration={integration} secret={secret} />
      ))}
    </Stack>
  );
}

/**
Said once after an address change that forgot typed keys.
*/
export function ClearedKeys({ labels }: { labels: readonly string[] }) {
  if (labels.length === 0) return null;
  const them = labels.length === 1 ? 'it' : 'them';
  return (
    <Callout kind="info" title="Type the key again">
      {`${labels.join(' and ')} cleared. Type ${them} again for the new address.`}
    </Callout>
  );
}
