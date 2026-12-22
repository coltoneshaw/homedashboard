import { SimpleGrid, Group, Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import { Badge, Button, Segments, Text, Tile, Title } from '@/shared/ds';
import { Page } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { daySpan } from '@/lib/dates';
import { useGoalContainers } from './api/useGoalContainers';
import { sampleYear } from './goalsFixtures';
import { rollupTones, yearOf } from './yearContainers';

/**
Our year: the year's name and note, the parts of life the goals hang from,
and what keeps the plan alive through the year.
*/
export function YearPage() {
  const navigate = useNavigate();
  const containers = useGoalContainers();

  return (
    <Page
      isSample
      status={
        <Badge tone="plain" size="lg" visibleFrom="md">
          {containers.data === undefined
            ? 'Our year'
            : (yearOf(containers.data).year?.name ?? 'Our year')}
        </Badge>
      }
    >
      <SimpleGrid cols={{ base: 1, md: 3 }} spacing="lg" flex={1}>
        <QueryState query={containers} errorTitle="Could not load the year">
          {(list) => {
            const { year, pillars } = yearOf(list);
            return (
              <>
                <Tile tone="dark" label="Our year" isRaised h="100%">
                  <Title order={1}>{year?.name ?? 'Our year'}</Title>
                  {(year?.note ?? '') === '' ? null : <Text size="lg">{year?.note}</Text>}
                  {year?.startOn === undefined || year.endOn === undefined ? null : (
                    <Text tone="quiet">{daySpan(year.startOn, year.endOn)}</Text>
                  )}
                </Tile>
                <Stack gap="lg" flex={1}>
                  {pillars.map((pillar) => (
                    <Tile key={pillar.id} label={pillar.name} hint={pillar.rollup.label} h="100%">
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
        <Stack gap="lg" flex={1}>
          <Tile label="Keeping it alive" h="100%">
            {sampleYear.rhythm.map((beat) => (
              <Group key={beat.name} justify="space-between" wrap="nowrap">
                <Stack gap={0}>
                  <Text kind="strong">{beat.name}</Text>
                  <Text tone="quiet" size="sm">
                    {beat.detail}
                  </Text>
                </Stack>
                <Badge tone="plain">{`Next: ${beat.next}`}</Badge>
              </Group>
            ))}
            <Button
              mt="auto"
              kind="family"
              onClick={() => {
                void navigate('/goals/reset');
              }}
            >
              Open the Sunday reset
            </Button>
          </Tile>
          <Tile
            label="Planning retreat"
            hint={`${sampleYear.retreat.done} of ${sampleYear.retreat.sessions} sessions`}
          >
            <Segments
              total={sampleYear.retreat.sessions}
              filled={sampleYear.retreat.done}
              label="Retreat sessions done"
            />
            <Text tone="quiet">{`Next: ${sampleYear.retreat.next}`}</Text>
          </Tile>
          <Tile label={`${sampleYear.year} dates to protect`} h="100%">
            {sampleYear.dates.map((date) => (
              <Group key={date.what} justify="space-between" wrap="nowrap">
                <Text kind="strong">{date.what}</Text>
                <Text tone="quiet">{date.when}</Text>
              </Group>
            ))}
          </Tile>
        </Stack>
      </SimpleGrid>
    </Page>
  );
}
