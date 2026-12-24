import { Box, SimpleGrid, Group, Stack } from '@mantine/core';
import { Badge, ListRow, RowList, Text, Tile, Title } from '@/shared/ds';
import { Page, useOpenSheet } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { daySpan } from '@/lib/dates';
import type { Goal } from '@/lib/wire';
import { GOAL_SHEET } from './goalsBoard';
import { useGoalContainers } from './api/useGoalContainers';
import { useGoalList } from './api/useGoalList';
import { standingOf, trackOf } from './lists/goalLines';
import { partsOf, rollupTones, yearOf } from './yearContainers';

/**
Our year: the year's name and note, the parts of life the goals hang from,
and what keeps the plan alive through the year.
*/
export function YearPage() {
  const containers = useGoalContainers();
  const goalList = useGoalList({ state: 'active' });

  return (
    <Page
      status={
        <Box visibleFrom="md">
          <Text kind="strong">
            {containers.data === undefined
              ? 'Our year'
              : (yearOf(containers.data).year?.name ?? 'Our year')}
          </Text>
        </Box>
      }
    >
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg" style={{ alignItems: 'start' }}>
        <QueryState query={containers} errorTitle="Could not load the year">
          {(list) => {
            const { year } = yearOf(list);
            const parts = partsOf(list);
            return (
              <QueryState query={goalList} errorTitle="Could not load the goals">
                {({ goals }) => {
                  const within = (id: number | undefined): Goal[] =>
                    goals.filter((goal) => goal.containerId === id);
                  return (
                    <>
                      <Tile tone="dark" label="Our year" isRaised h="auto">
                        <Title order={1}>{year?.name ?? 'Our year'}</Title>
                        {(year?.note ?? '') === '' ? null : <Text size="lg">{year?.note}</Text>}
                        {year?.startOn === undefined || year.endOn === undefined ? null : (
                          <Text tone="quiet">{daySpan(year.startOn, year.endOn)}</Text>
                        )}
                        <GoalLines goals={within(year?.id)} />
                      </Tile>
                      <Stack gap="lg">
                        {parts.map((pillar) => (
                          <Tile
                            key={pillar.id}
                            label={pillar.name}
                            hint={pillar.rollup.label}
                            h="auto"
                          >
                            {pillar.note === '' ? null : <Text>{pillar.note}</Text>}
                            <GoalLines goals={within(pillar.id)} />
                            <Group gap="xs">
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
            );
          }}
        </QueryState>
      </SimpleGrid>
    </Page>
  );
}

/**
The goals in one part of the year, a line each: its title and where it stands.
*/
function GoalLines({ goals }: { goals: readonly Goal[] }) {
  const { open } = useOpenSheet();
  if (goals.length === 0) return null;
  return (
    <RowList label="Goals" isRuled>
      {goals.map((goal) => {
        const track = trackOf(goal);
        return (
          <ListRow
            key={goal.id}
            name={goal.title}
            onOpen={() => {
              open(GOAL_SHEET, String(goal.seriesId));
            }}
            {...(track && { value: standingOf(goal, track) })}
          />
        );
      })}
    </RowList>
  );
}
