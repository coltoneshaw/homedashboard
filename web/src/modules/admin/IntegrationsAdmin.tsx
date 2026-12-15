import { Code, Group, SimpleGrid, Stack, TextInput } from '@mantine/core';
import { useState } from 'react';
import type { Integration } from '@/lib/wire';
import { Badge, Button, Callout, Panel, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useCheckIntegration, useIntegrations, useSetIntegration } from './useIntegrations';

const states = {
  planned: { words: 'Planned', tone: 'plain' },
  needs_setup: { words: 'Needs setting up', tone: 'attention' },
  ready: { words: 'Not tried yet', tone: 'plain' },
  connected: { words: 'Connected', tone: 'good' },
  failing: { words: 'Not answering', tone: 'urgent' },
} as const;

/**
One outside system: what it brings, how it is doing, what the server still
needs to be started with, and the fields a parent fills in.
*/
function IntegrationCard({ integration }: { integration: Integration }) {
  const set = useSetIntegration();
  const check = useCheckIntegration();
  const [typed, setTyped] = useState<Record<string, string>>({});
  const state = states[integration.state];
  const valueOf = (key: string, kept: string) => typed[key] ?? kept;
  const isChanged = integration.fields.some(
    (field) => valueOf(field.key, field.value) !== field.value,
  );
  const error = set.error ?? check.error;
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
            {integration.canCheck ? (
              <Button
                kind="quiet"
                disabled={integration.state === 'needs_setup' || isChanged || check.isPending}
                onClick={() => {
                  check.mutate(integration.key);
                }}
              >
                Check now
              </Button>
            ) : null}
          </Group>
        )}
      </Stack>
    </Panel>
  );
}

/**
Admin, Integrations: the outside systems the dashboard reads from. Each is
declared by the module that uses it; the ones the plan names and nobody has
built yet are listed as planned.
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
        {(list) => (
          <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }} role="list" aria-label="Integrations">
            {list.integrations.map((integration) => (
              <IntegrationCard key={integration.key} integration={integration} />
            ))}
          </SimpleGrid>
        )}
      </QueryState>
    </Stack>
  );
}
