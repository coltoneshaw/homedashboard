import { SimpleGrid, Group, Stack } from '@mantine/core';
import { Badge, Text, Tile, Title } from '@/shared/ds';
import { Page } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { daySpan } from '@/lib/dates';
import { useGoalContainers } from './api/useGoalContainers';
import { rollupTones, yearOf } from './yearContainers';

/**
Our year: the year's name and note, the parts of life the goals hang from,
and what keeps the plan alive through the year.
*/
export function YearPage() {
  const containers = useGoalContainers();

  return (
    <Page
      status={
        <Badge tone="plain" size="lg" visibleFrom="md">
          {containers.data === undefined
            ? 'Our year'
            : (yearOf(containers.data).year?.name ?? 'Our year')}
        </Badge>
      }
    >
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg" flex={1}>
        <QueryState query={containers} errorTitle="Could not load the year">
          {(list) => {
            const { year, pillars } = yearOf(list);
            return (
              <>
                <Tile tone="dark" label="Our year" isRaised h={{ base: 'auto', md: '100%' }}>
                  <Title order={1}>{year?.name ?? 'Our year'}</Title>
                  {(year?.note ?? '') === '' ? null : <Text size="lg">{year?.note}</Text>}
                  {year?.startOn === undefined || year.endOn === undefined ? null : (
                    <Text tone="quiet">{daySpan(year.startOn, year.endOn)}</Text>
                  )}
                </Tile>
                <Stack gap="lg" flex={1}>
                  {pillars.map((pillar) => (
                    <Tile
                      key={pillar.id}
                      label={pillar.name}
                      hint={pillar.rollup.label}
                      h={{ base: 'auto', md: '100%' }}
                    >
                      {pillar.note === '' ? null : <Text>{pillar.note}</Text>}
                      <Group gap="xs" mt="auto">
                        {pillar.rollup.parts.map((part) => (
                          <Badge key={part.label} size="lg" tone={rollupTones[part.tone]}>
                            {part.label}
                          </Badge>
                        ))}
                      </Group>
                    </Tile>
                  ))}
                </Stack>
              </>
            );
          }}
        </QueryState>
      </SimpleGrid>
    </Page>
  );
}
