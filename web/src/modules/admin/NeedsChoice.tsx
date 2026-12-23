import type { ReactNode } from 'react';
import { useState } from 'react';
import type { Integration } from '@/lib/wire';
import { Form, Panel, Text } from '@/shared/ds';
import { useIntegrationChoices, useSetIntegration } from './useIntegrations';

/**
One pick, saved as one setting: a list to choose from, Save kept off until
something is chosen, and the other settings sent along (the server replaces
them all). The one part under the budget pick and the album pick, so a pick
looks and works the same wherever it is asked.
*/
export function ChoiceSave({
  integration,
  field,
  label,
  options,
  isSearchable = false,
  current = '',
  isSameBlocked = false,
  loadError,
  onSaved,
  busyWords,
  onCancel,
  children,
}: {
  integration: Integration;
  field: string;
  label: string;
  options: readonly { value: string; label: string }[];
  isSearchable?: boolean;
  // What is picked now. Where `isSameBlocked`, Save stays off until another is chosen.
  current?: string;
  isSameBlocked?: boolean;
  // Why the list could not be had, said where a refused save is said.
  loadError?: string | undefined;
  // Called once the server has kept the pick.
  onSaved?: () => void;
  // Said while the server saves, when saving takes a moment.
  busyWords?: string;
  onCancel?: () => void;
  // Beside the list, told what is chosen: a preview.
  children?: (picked: string) => ReactNode;
}) {
  const set = useSetIntegration();
  const [picked = current, setPicked] = useState<string>();
  const kept = Object.fromEntries(integration.fields.map((each) => [each.key, each.value]));
  const value = picked;
  return (
    <>
      <Form<Record<string, string>>
        fields={[{ kind: 'select', key: field, label, options, isSearchable }]}
        value={{ [field]: value }}
        onChange={(next) => {
          setPicked(next[field]);
        }}
        error={set.error?.message ?? loadError}
        isBusy={set.isPending}
        isDisabled={value === '' || (isSameBlocked && value === current)}
        {...(onCancel && { onCancel })}
        onSubmit={(next) => {
          set.mutate(
            { key: integration.key, settings: { ...kept, [field]: next[field] ?? '' } },
            {
              onSuccess: () => {
                onSaved?.();
              },
            },
          );
        }}
      >
        {children?.(value)}
      </Form>
      {busyWords !== undefined && set.isPending ? (
        <Text size="sm" tone="quiet" role="status">
          {busyWords}
        </Text>
      ) : null}
    </>
  );
}

/**
What a connected system waits for a parent to pick: the server's sentence and
a list of what can be picked. It is built from `needs` alone (the setting's
key and the sentence), so any integration that waits for a choice, a budget
or an album, gets the same part. Saving sets that one setting; the row then
reads as connected and the picker goes. Nothing here is an error.
*/
export function NeedsChoice({ integration }: { integration: Integration }) {
  const needs = integration.needs;
  const choices = useIntegrationChoices(integration.key, needs?.field);
  if (needs === undefined) return null;
  const options = choices.data?.choices ?? [];
  const current = integration.fields.find((each) => each.key === needs.field)?.value ?? '';
  return (
    <Panel kind="outlined" p="md">
      <ChoiceSave
        integration={integration}
        field={needs.field}
        label={needs.message}
        options={options}
        isSearchable={options.length > 8}
        current={current}
        loadError={choices.error?.message}
      />
      {options.length === 0 && choices.isSuccess ? (
        <Text size="sm" tone="quiet">
          Nothing to pick from.
        </Text>
      ) : null}
    </Panel>
  );
}
