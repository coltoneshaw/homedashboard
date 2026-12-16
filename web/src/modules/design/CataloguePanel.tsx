import { Group, Stack } from '@mantine/core';
import { Badge, DataTable, Text, Title } from '@/shared/ds';
import { catalogueOf, useRegistry } from '@/shared/board';

// Five widths by three heights: a widget that lists them all takes any shape.
const EVERY_SHAPE = 15;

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
      <DataTable
        isPlain
        columns={[
          {
            header: 'Module',
            isRowHeader: true,
            cell: (entry) => (
              <>
                <Text kind="strong">{entry.name}</Text>
                <Text size="sm" tone="quiet">
                  {entry.id}
                </Text>
              </>
            ),
          },
          {
            header: 'Widgets',
            cell: (entry) => (
              <Stack gap="xs">
                {entry.widgets.map((widget) => (
                  <Group key={widget.id} gap="xs">
                    <Text size="sm" kind="strong">
                      {widget.name}
                    </Text>
                    <Text size="sm" tone="quiet">
                      {widget.id}
                    </Text>
                    {widget.sizes.length === EVERY_SHAPE ? (
                      <Badge
                        tone="plain"
                        size="sm"
                      >{`Any shape, starts ${widget.sizes[0] ?? ''}`}</Badge>
                    ) : (
                      widget.sizes.map((size) => (
                        <Badge key={size} tone="plain" size="sm">
                          {size}
                        </Badge>
                      ))
                    )}
                    {widget.isRepeatable ? <Badge size="sm">Any number</Badge> : null}
                    {widget.settings.map((field) => (
                      <Badge key={field.key} size="sm" tone="plain">
                        {`Set: ${field.label}`}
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
            ),
          },
          {
            header: 'Sheets',
            cell: (entry) => <Text size="sm">{entry.sheets.join(', ')}</Text>,
          },
          {
            header: 'Numbers',
            cell: (entry) => (
              <Text size="sm">{entry.hasMetrics ? 'What its server sends the reader' : ''}</Text>
            ),
          },
          {
            header: 'Admin',
            cell: (entry) => (
              <Text size="sm">{entry.admin.map((section) => section.label).join(', ')}</Text>
            ),
          },
        ]}
        rows={catalogueOf(modules)}
        rowKey={(entry) => entry.id}
        minWidth={720}
      />
    </Stack>
  );
}
