import { Group, Stack, Table } from '@mantine/core';
import { Badge, Text, Title } from '@/shared/ds';
import { catalogueOf, useRegistry } from '@/shared/board';

/**
What every module that is switched on brings to the wall: its tiles and the
shapes each can take, the sheets it can open, the numbers a goal can follow
and its Admin sections. Read from the same list the shell is built from.
*/
export function CataloguePanel() {
  const { modules } = useRegistry();
  return (
    <Stack gap="md">
      <Stack gap="xs">
        <Title order={3}>Modules and their widgets</Title>
        <Text tone="quiet">
          Everything a board can hold, by the module that owns it. The first shape is the one a tile
          starts in.
        </Text>
      </Stack>
      <Table.ScrollContainer minWidth={720}>
        <Table verticalSpacing="sm">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Module</Table.Th>
              <Table.Th>Widgets</Table.Th>
              <Table.Th>Sheets</Table.Th>
              <Table.Th>Numbers</Table.Th>
              <Table.Th>Admin</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {catalogueOf(modules).map((entry) => (
              <Table.Tr key={entry.id}>
                <Table.Th scope="row">
                  <Text kind="strong">{entry.name}</Text>
                  <Text size="sm" tone="quiet">
                    {entry.id}
                  </Text>
                </Table.Th>
                <Table.Td>
                  <Stack gap="xs">
                    {entry.widgets.map((widget) => (
                      <Group key={widget.id} gap="xs">
                        <Text size="sm" kind="strong">
                          {widget.name}
                        </Text>
                        <Text size="sm" tone="quiet">
                          {widget.id}
                        </Text>
                        {widget.sizes.map((size) => (
                          <Badge key={size} tone="plain" size="sm">
                            {size}
                          </Badge>
                        ))}
                        {widget.isPersonal ? <Badge size="sm">One person</Badge> : null}
                        {widget.isParentsOnly ? <Badge size="sm">Parents only</Badge> : null}
                        {widget.notices.map((type) => (
                          <Badge key={type} size="sm" tone="plain">
                            {type}
                          </Badge>
                        ))}
                      </Group>
                    ))}
                  </Stack>
                </Table.Td>
                <Table.Td>
                  <Text size="sm">{entry.sheets.join(', ')}</Text>
                </Table.Td>
                <Table.Td>
                  <Text size="sm">{entry.metrics.map((metric) => metric.name).join(', ')}</Text>
                </Table.Td>
                <Table.Td>
                  <Text size="sm">{entry.admin.map((section) => section.label).join(', ')}</Text>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  );
}
