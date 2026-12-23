import { useState } from 'react';
import type { Integration } from '@/lib/wire';
import { Form, Panel, Text } from '@/shared/ds';
import { useIntegrationChoices, useSetIntegration } from './useIntegrations';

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
  const set = useSetIntegration();
  const [picked, setPicked] = useState<string>();
  if (needs === undefined) return null;
  const options = choices.data?.choices ?? [];
  const kept = Object.fromEntries(integration.fields.map((field) => [field.key, field.value]));
  const value = picked ?? kept[needs.field] ?? '';
  return (
    <Panel kind="outlined" p="md">
      <Form<Record<string, string>>
        fields={[
          {
            kind: 'select',
            key: needs.field,
            label: needs.message,
            options,
            isRequired: true,
            isSearchable: options.length > 8,
          },
        ]}
        value={{ [needs.field]: value }}
        onChange={(next) => {
          setPicked(next[needs.field]);
        }}
        error={set.error?.message ?? choices.error?.message}
        isBusy={set.isPending}
        isDisabled={value === ''}
        onSubmit={(next) => {
          set.mutate({
            key: integration.key,
            settings: { ...kept, [needs.field]: next[needs.field] ?? '' },
          });
        }}
      />
      {options.length === 0 && choices.isSuccess ? (
        <Text size="sm" tone="quiet">
          Nothing to pick from.
        </Text>
      ) : null}
    </Panel>
  );
}
