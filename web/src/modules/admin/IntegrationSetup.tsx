import { Group, Stack } from '@mantine/core';
import { useState } from 'react';
import { dayOf, shortDay } from '@/lib/dates';
import type { Integration, IntegrationField, IntegrationSecret } from '@/lib/wire';
import { useFamily, useNow } from '@/shared/board';
import { Button, ConfirmDialog, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { ALBUM, environmentWords, noTypingWords } from './integrationWords';
import { useAllIntegrationChoices, useClearSecret, useSetIntegration } from './useIntegrations';

// The longest a key may be: what the server takes.
const KEY_LIMIT = 4096;

// Fields a pick step on the card owns, by the integration whose card draws
// the pick: the dialog does not draw them, and a pick is refused in the same
// save as an address or a key. Only the place that draws a pick may hide its
// field. The server has no flag for it: the card step owns it.
const PICKED_ON_THE_CARD: Record<string, ReadonlySet<string>> = {
  immich: new Set([ALBUM]),
};

// Said on a field picked alone while the connection is not made yet.
const SAVE_FIRST = 'Save the address and key first.';

// A secret's field in the draft is named so it cannot meet a setting's key.
const secretKey = (name: string) => `secret:${name}`;

type Draft = Record<string, string>;

/**
Where one key stands, beside its label: never the key itself. A key that no
longer opens says so in the server's sentence.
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

function settingField(field: IntegrationField, isLinkShown: boolean): FormField<Draft> | undefined {
  // The link address is hidden until it differs or a parent asks for it.
  if (!isLinkShown && field.isLink) return undefined;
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
  onSaved,
  onOpened,
}: {
  integration: Integration;
  onCleared: (labels: string[]) => void;
  onSaved: () => void;
  onOpened: () => void;
}) {
  const { timezone } = useNow();
  const family = useFamily();
  const nameOf = (personId: number) => family.people.find((person) => person.id === personId)?.name;
  const picked = PICKED_ON_THE_CARD[integration.key];
  const isAlone = (key: string) => integration.fields.some((f) => f.key === key && f.isPickedAlone);
  // The connection is made once it is set up: a picker can ask for its list.
  const isConnected = integration.state !== 'needs_setup' && integration.state !== 'planned';
  // A key set by a person has no box until Replace is pressed.
  const [replacing, setReplacing] = useState<readonly string[]>([]);
  const [pickError, setPickError] = useState<Record<string, string>>({});
  const [isOpen, setIsOpen] = useState(false);
  const [isLinkAsked, setIsLinkAsked] = useState(false);
  const [saidSoFar, setSaidSoFar] = useState<string>();
  const set = useSetIntegration();
  const clear = useClearSecret();
  const [clearing, setClearing] = useState<IntegrationSecret>();
  const choiceKeys = integration.fields
    .filter((f) => f.kind === 'choice' && f.key !== integration.needs?.field && !picked?.has(f.key))
    .map((f) => f.key);
  // A pick made alone asks for its list only once the connection is made.
  const lists = useAllIntegrationChoices(
    integration.key,
    choiceKeys.map((field) => ({ field, isAsked: isConnected || !isAlone(field) })),
    isOpen,
  );
  const kept: Draft = Object.fromEntries(integration.fields.map((f) => [f.key, f.value]));
  const [draft = kept, setDraft] = useState<Draft>();
  const address = integration.fields.find((f) => f.kind === 'text' && !f.isLink);
  const link = integration.fields.find((f) => f.isLink);
  const isLinkShown =
    isLinkAsked ||
    (link !== undefined && link.value !== '' && link.value !== (address?.value ?? ''));
  // Typing keys is off for the whole integration: said once, no inputs.
  const isOff = integration.secrets.length > 0 && !integration.canTypeSecrets;

  // The server says which setting is the address: changing it clears typed keys.
  const isAddressChanged = integration.fields.some(
    (f) => f.isAddress && (draft[f.key] ?? f.value) !== f.value,
  );
  // A key that is set has a line and Replace, never an empty box. An address
  // change asks for it again, so the box is there then. Only a box that is
  // shown counts: what was typed in one that went away is never sent.
  const isBoxShown = (secret: IntegrationSecret) => {
    if (!secret.canType) return false;
    const isKept = secret.source === 'typed' && secret.isSet;
    return !isKept || replacing.includes(secret.name) || isAddressChanged;
  };
  const isTyped = (secret: IntegrationSecret, value: Draft) =>
    isBoxShown(secret) && (value[secretKey(secret.name)] ?? '') !== '';
  const hasTypedKey = integration.secrets.some((secret) => isTyped(secret, draft));
  // A list that could not be had says so on its own field.
  const listErrors: Record<string, string> = {};
  const fields: FormField<Draft>[] = [];
  const dialogFields = integration.fields.filter(
    (field) => field.key !== integration.needs?.field && !picked?.has(field.key),
  );
  for (const field of dialogFields) {
    if (field.kind === 'choice') {
      const at = choiceKeys.indexOf(field.key);
      const list = lists[at];
      if (list?.error) listErrors[field.key] = list.error.message;
      const offered = list?.data?.choices ?? [];
      fields.push({
        kind: 'select',
        key: field.key,
        label: field.label,
        ...(isAlone(field.key) && !isConnected && { isDisabled: true, description: SAVE_FIRST }),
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
    const isKept = secret.source === 'typed' && secret.isSet;
    if (!isBoxShown(secret)) continue;
    fields.push({
      kind: 'secret',
      key: secretKey(secret.name),
      label: isKept
        ? `New ${secret.label}`
        : `${secret.label}: ${stateOf(secret, timezone, nameOf)}`,
      ...(secret.help && { description: secret.help }),
      isKey: true,
      maxLength: KEY_LIMIT,
    });
  }

  // The whole save, both writes: nothing beside Save acts until it ends.
  const [isSaving, setIsSaving] = useState(false);
  const close = () => {
    setIsOpen(false);
    setDraft(undefined);
    setSaidSoFar(undefined);
    setPickError({});
    setReplacing([]);
    set.reset();
  };

  const save = async (value: Draft) => {
    setIsSaving(true);
    setSaidSoFar(undefined);
    setPickError({});
    const valueOf = (f: IntegrationField) => value[f.key] ?? f.value;
    const typed = integration.secrets.filter((secret) => isTyped(secret, value));
    const secrets = Object.fromEntries(
      typed.map((secret) => [secret.name, value[secretKey(secret.name)] ?? '']),
    );
    const picks = integration.fields.filter((f) => isAlone(f.key) && valueOf(f) !== f.value);
    // A pick made beside a key or a new address is a second write, after it.
    const isTwoWrites = picks.length > 0 && (typed.length > 0 || isAddressChanged);
    const first = Object.fromEntries(
      integration.fields.map((f) => [f.key, isTwoWrites && isAlone(f.key) ? f.value : valueOf(f)]),
    );
    const all = Object.fromEntries(integration.fields.map((f) => [f.key, valueOf(f)]));
    let isFirstKept = false;
    try {
      // One write: the settings and the keys together, all or nothing.
      const answer = await set.mutateAsync({
        key: integration.key,
        settings: first,
        ...(typed.length > 0 && { secrets }),
      });
      set.reset();
      isFirstKept = true;
      onSaved();
      const gone = answer.secretsCleared ?? [];
      onCleared(
        answer.secrets.filter((secret) => gone.includes(secret.name)).map((secret) => secret.label),
      );
      if (isTwoWrites) {
        // The keys are saved: the boxes let go of them before the pick is tried.
        setDraft(
          Object.fromEntries(Object.entries(value).filter(([name]) => !name.startsWith('secret:'))),
        );
        await set.mutateAsync({ key: integration.key, settings: all });
      }
      close();
    } catch (error) {
      const why = error instanceof Error ? error.message : 'It did not work.';
      if (isTwoWrites && isFirstKept) {
        setSaidSoFar('Saved. The pick was not.');
        setPickError(Object.fromEntries(picks.map((f) => [f.key, why])));
      } else setSaidSoFar(why);
    } finally {
      set.reset();
      setIsSaving(false);
    }
  };

  return (
    <>
      <Button
        kind={integration.state === 'needs_setup' ? 'primary' : 'quiet'}
        onClick={() => {
          setIsOpen(true);
          onOpened();
        }}
      >
        {integration.state === 'needs_setup' ? 'Set up' : 'Edit'}
      </Button>
      <Dialog
        opened={isOpen}
        onClose={() => {
          // Escape and the cross wait for the save, as Cancel does.
          if (!isSaving) close();
        }}
        title={`${integration.state === 'needs_setup' ? 'Set up' : 'Edit'} ${integration.name}`}
      >
        <Form<Draft>
          fields={fields}
          value={draft}
          onChange={setDraft}
          onCancel={close}
          error={saidSoFar}
          fieldErrors={{ ...listErrors, ...pickError }}
          isBusy={isSaving}
          onSubmit={save}
        >
          <Stack gap="xs">
            {isSaving && (isAddressChanged || hasTypedKey) ? (
              <Text size="sm" tone="quiet" role="status">
                Checking...
              </Text>
            ) : null}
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
                <Group key={secret.name} gap="xs" justify="space-between">
                  <Text size="sm">
                    {secret.label}: {stateOf(secret, timezone, nameOf)}
                  </Text>
                  <Group gap="xs">
                    {isAddressChanged || replacing.includes(secret.name) ? null : (
                      <Button
                        kind="quiet"
                        size="compact-sm"
                        disabled={isSaving}
                        aria-label={`Replace ${secret.label}`}
                        onClick={() => {
                          setReplacing([...replacing, secret.name]);
                        }}
                      >
                        Replace
                      </Button>
                    )}
                    <Button
                      kind="soft-danger"
                      size="compact-sm"
                      disabled={isSaving}
                      aria-label={`Clear ${secret.label}`}
                      onClick={() => {
                        setClearing(secret);
                      }}
                    >
                      Clear
                    </Button>
                  </Group>
                </Group>
              ))}
            {integration.secrets
              .filter((secret) => !secret.canType)
              .map((secret) => (
                <Text key={secret.name} size="sm" tone="quiet">
                  {secret.label}: {stateOf(secret, timezone, nameOf)}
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
