import { Group, SimpleGrid, Stack } from '@mantine/core';
import { Badge, Callout, Panel, Text, Title } from '@/shared/ds';
import { sampleIntegrations } from './adminFixtures';

/**
Admin, Integrations: the outside services and what each one will feed.
*/
export function IntegrationsAdmin() {
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Integrations</Title>
        <Text tone="quiet">Outside services the dashboard reads from.</Text>
      </Stack>
      <Callout kind="info" title="Nothing is connected yet">
        The wall runs on sample content until each service is connected here.
      </Callout>
      <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }}>
        {sampleIntegrations.map((service) => (
          <Panel key={service.name} kind="outlined" p="md">
            <Stack gap="xs">
              <Group justify="space-between" wrap="nowrap">
                <Title order={3} size="h4">
                  {service.name}
                </Title>
                <Badge tone="plain">Not connected</Badge>
              </Group>
              <Text tone="quiet">{service.feeds}</Text>
            </Stack>
          </Panel>
        ))}
      </SimpleGrid>
    </Stack>
  );
}
