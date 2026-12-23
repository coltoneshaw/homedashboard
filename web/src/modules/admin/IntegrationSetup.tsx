import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { Integration, IntegrationField, IntegrationSecret } from '@/lib/wire';
import { Button, ConfirmDialog, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { ALBUM, environmentWords, noTypingWords } from './integrationWords';
import { useAllIntegrationChoices, useClearSecret, useSetIntegration } from './useIntegrations';

// The longest a key may be: what the server takes.
const KEY_LIMIT = 4096;

// The field that is where a link to the system opens, when it is not the
// address the server calls. Hidden until it differs or a parent asks for it.
// The backend's `isLink` flag on a field replaces this constant when it lands.
const LINK_FIELD = 'publicUrl';

// Fields a pick step on the card owns. The dialog does not draw them, and a
// pick is refused in the same save as an address or a key.
const PICKED_ON_THE_CARD = new Set([ALBUM]);

// A secret's field in the draft is named so it cannot meet a setting's key.
const secretKey = (name: string) => `secret:${name}`;

type Draft = Record<string, string>;

/**
Where one key stands, beside its label: never the key itself.
*/
function stateOf(secret: IntegrationSecret): string {
  if (secret.source === 'environment') return environmentWords;
  return secret.isSet ? 'Set' : 'Not set';
}

function settingField(field: IntegrationField, isLinkShown: boolean): FormField<Draft> | undefined {
  if (!isLinkShown && field.key === LINK_FIELD) return undefined;
  return {
    kind: 'text',
    key: field.key,
    label: field.label,
    description: field.help,
    isRequired: field.isRequired,
  };
}

/**
One button, Set up or Edit, and the one dialog it opens: every setting of the
integration drawn by its kind (any number of choice fields, each with its own
list), then each key, never shown and never prefilled. One Save.
*/
export function IntegrationSetup({
  integration,
  onCleared,
}: {
  integration: Integration;
  onCleared: (labels: string[]) => void;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const [isLinkAsked, setIsLinkAsked] = useState(false);
  const [saidSoFar, setSaidSoFar] = useState<string>();
  const set = useSetIntegration();
  const clear = useClearSecret();
  const [clearing, setClearing] = useState<IntegrationSecret>();
  const choiceKeys = integration.fields
    .filter(
      (f) =>
        f.kind === 'choice' && f.key !== integration.needs?.field && !PICKED_ON_THE_CARD.has(f.key),
    )
    .map((f) => f.key);
  const lists = useAllIntegrationChoices(integration.key, choiceKeys, isOpen);
  const kept: Draft = Object.fromEntries(integration.fields.map((f) => [f.key, f.value]));
  const [draft = kept, setDraft] = useState<Draft>();
  const address = integration.fields.find((f) => f.kind === 'text' && f.key !== LINK_FIELD);
  const link = integration.fields.find((f) => f.key === LINK_FIELD);
  const isLinkShown =
    isLinkAsked ||
    (link !== undefined && link.value !== '' && link.value !== (address?.value ?? ''));
  // Typing keys is off for the whole integration: said once, no inputs.
  const isOff = integration.secrets.length > 0 && !integration.canTypeSecrets;

  const isAddressChanged = integration.fields.some(
    (f) => f.kind === 'text' && f.key !== LINK_FIELD && (draft[f.key] ?? f.value) !== f.value,
  );
  const fields: FormField<Draft>[] = [];
  const dialogFields = integration.fields.filter(
    (field) => field.key !== integration.needs?.field && !PICKED_ON_THE_CARD.has(field.key),
  );
  for (const field of dialogFields) {
    if (field.kind === 'choice') {
      const at = choiceKeys.indexOf(field.key);
      const list = lists[at];
      const offered = list?.data?.choices ?? [];
      fields.push({
        kind: 'select',
        key: field.key,
        label: field.label,
        // An optional choice can be put back to none.
        options: [
          ...(field.isRequired ? [] : [{ value: '', label: 'None' }]),
          ...(offered.some((o) => o.value === field.value) || field.value === ''
            ? offered
            : [{ value: field.value, label: field.valueName ?? field.value }, ...offered]),
        ],
      });
    } else {
      const drawn = settingField(field, isLinkShown);
      if (drawn) fields.push(drawn);
    }
  }
  for (const secret of integration.secrets) {
    if (!secret.canType) continue;
    fields.push({
      kind: 'secret',
      key: secretKey(secret.name),
      label: `${secret.label}: ${stateOf(secret)}`,
      ...(secret.help && { description: secret.help }),
      isKey: true,
      maxLength: KEY_LIMIT,
    });
  }

  const close = () => {
    setIsOpen(false);
    setDraft(undefined);
    setSaidSoFar(undefined);
    set.reset();
  };

  const save = async (value: Draft) => {
    setSaidSoFar(undefined);
    const settings = Object.fromEntries(
      integration.fields.map((f) => [f.key, value[f.key] ?? f.value]),
    );
    const typed = integration.secrets.filter(
      (secret) => secret.canType && (value[secretKey(secret.name)] ?? '') !== '',
    );
    const secrets = Object.fromEntries(
      typed.map((secret) => [secret.name, value[secretKey(secret.name)] ?? '']),
    );
    try {
      // One write: the settings and the keys together, all or nothing.
      const answer = await set.mutateAsync({
        key: integration.key,
        settings,
        ...(typed.length > 0 && { secrets }),
      });
      const gone = answer.secretsCleared ?? [];
      onCleared(
        answer.secrets.filter((secret) => gone.includes(secret.name)).map((secret) => secret.label),
      );
      close();
    } catch (error) {
      setSaidSoFar(error instanceof Error ? error.message : 'It did not work.');
    } finally {
      set.reset();
    }
  };

  return (
    <>
      <Button
        kind={integration.state === 'needs_setup' ? 'primary' : 'quiet'}
        onClick={() => {
          setIsOpen(true);
        }}
      >
        {integration.state === 'needs_setup' ? 'Set up' : 'Edit'}
      </Button>
      <Dialog
        opened={isOpen}
        onClose={close}
        title={`${integration.state === 'needs_setup' ? 'Set up' : 'Edit'} ${integration.name}`}
      >
        <Form<Draft>
          fields={fields}
          value={draft}
          onChange={setDraft}
          onCancel={close}
          error={saidSoFar}
          isBusy={set.isPending}
          onSubmit={save}
        >
          <Stack gap="xs">
            {integration.fields.map((field) => {
              const list = lists[choiceKeys.indexOf(field.key)];
              return field.kind === 'choice' && list?.error ? (
                <Text key={field.key} size="sm" tone="attention" role="alert">
                  {field.label}: {list.error.message}
                </Text>
              ) : null;
            })}
            {integration.secrets
              .filter((secret) => secret.source === 'typed' && secret.isSet)
              .filter((secret) => isAddressChanged && (draft[secretKey(secret.name)] ?? '') === '')
              .map((secret) => (
                <Text key={secret.name} size="sm" tone="attention" role="status">
                  The address changed, so type the {secret.label} again.
                </Text>
              ))}
            {link === undefined || isLinkShown ? null : (
              <Button
                kind="quiet"
                size="compact-sm"
                onClick={() => {
                  setIsLinkAsked(true);
                }}
              >
                Use a different link address
              </Button>
            )}
            {isOff ? (
              <Text size="sm" tone="quiet">
                {noTypingWords}
              </Text>
            ) : null}
            {integration.secrets
              .filter((secret) => secret.source === 'typed' && secret.isSet)
              .map((secret) => (
                <Button
                  key={secret.name}
                  kind="soft-danger"
                  size="compact-sm"
                  onClick={() => {
                    setClearing(secret);
                  }}
                >
                  Clear {secret.label}
                </Button>
              ))}
            {integration.secrets
              .filter((secret) => !secret.canType)
              .map((secret) => (
                <Text key={secret.name} size="sm" tone="quiet">
                  {secret.label}: {stateOf(secret)}
                </Text>
              ))}
          </Stack>
        </Form>
      </Dialog>
      <ConfirmDialog
        opened={clearing !== undefined}
        title={`Clear the ${clearing?.label ?? 'key'}?`}
        confirmLabel="Clear"
        onClose={() => {
          setClearing(undefined);
        }}
        onConfirm={() =>
          clearing === undefined
            ? undefined
            : clear.mutateAsync({ key: integration.key, name: clearing.name })
        }
      >
        {integration.name} stops using it until it is typed again.
      </ConfirmDialog>
    </>
  );
}
