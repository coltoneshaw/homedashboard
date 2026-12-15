import { Alert, Badge, Button, ColorSwatch, Group, Stack, Table, Text, Title } from '@mantine/core';
import { presets } from '@/shared/ds';
import { themeRuns } from './adminFixtures';
import { useAdmin } from './adminStore';

const decorations = { none: 'None', lights: 'String of lights' } as const;

/**
Admin, Themes: the wall's presets, a preview of each one's colours, and which is showing.
*/
export function ThemesAdmin() {
  const [activeTheme, setActiveTheme] = useAdmin('activeTheme');
  const active = presets.find((preset) => preset.key === activeTheme);
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Themes</Title>
        <Text c="dimmed">
          A theme changes the banner, the colours and the decoration. It never moves anything or
          changes a person’s colour.
        </Text>
      </Stack>
      <Alert title={`The wall is showing ${active?.name ?? 'no theme'}`}>
        This is sample content. Once themes are saved to the server, the wall switches when you pick
        one here.
      </Alert>
      <Table.ScrollContainer minWidth={640}>
        <Table verticalSpacing="sm" striped>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Theme</Table.Th>
              <Table.Th>Colours</Table.Th>
              <Table.Th>Banner</Table.Th>
              <Table.Th>Decoration</Table.Th>
              <Table.Th>Runs</Table.Th>
              <Table.Th aria-label="Actions" />
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {presets.map((preset) => (
              <Table.Tr key={preset.key}>
                <Table.Td>{preset.name}</Table.Td>
                <Table.Td>
                  <Group gap="xs" wrap="nowrap" role="img" aria-label={`${preset.name} colours`}>
                    <ColorSwatch color={preset.ground} />
                    <ColorSwatch color={preset.primary[9]} />
                    <ColorSwatch color={preset.accent[5]} />
                    {preset.banner && <ColorSwatch color={preset.banner.fill[6]} />}
                  </Group>
                </Table.Td>
                <Table.Td>{preset.banner?.greeting ?? 'No banner'}</Table.Td>
                <Table.Td>{decorations[preset.decoration]}</Table.Td>
                <Table.Td>{themeRuns[preset.key] ?? 'Only when picked'}</Table.Td>
                <Table.Td>
                  <Group justify="flex-end">
                    {preset.key === activeTheme ? (
                      <Badge color="green">Showing now</Badge>
                    ) : (
                      <Button
                        size="compact-sm"
                        variant="light"
                        aria-label={`Show ${preset.name} now`}
                        onClick={() => {
                          setActiveTheme(preset.key);
                        }}
                      >
                        Show now
                      </Button>
                    )}
                  </Group>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  );
}
