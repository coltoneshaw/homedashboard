import { Box, SimpleGrid, Group, List, Stack } from '@mantine/core';
import { useNavigate } from 'react-router';
import {
  Badge,
  Button,
  PageBar,
  PersonAvatar,
  samplePeople,
  SchemeToggle,
  Segments,
  Text,
  Tile,
  Title,
} from '@/shared/ds';
import { Screen } from '@/shared/board';
import { sampleYear } from './goalsFixtures';
import { useGoals } from './goalsStore';

const tones = {
  'on-track': 'plain',
  push: 'family',
  behind: 'attention',
  done: 'strong',
} as const;

const words = {
  'on-track': 'On track',
  push: 'Needs a push',
  behind: 'Behind',
  done: 'Done',
} as const;

/**
Our year: the word the family chose, what it means, the three parts of
life the goals hang from, and what keeps the plan alive through the year.
Drafted on the family's plan; nothing here is agreed until the retreat.
*/
export function YearPage() {
  const navigate = useNavigate();
  const { goals } = useGoals();

  return (
    <Screen
      active="/goals"
      people={samplePeople}
      header={
        <PageBar
          title="Our year"
          onBack={() => {
            void navigate('/goals');
          }}
          actions={
            <>
              <Badge tone="plain" size="lg" visibleFrom="md">
                {`${sampleYear.year} · ${sampleYear.name}`}
              </Badge>
              <Badge tone="family" size="lg">
                Draft until the retreat
              </Badge>
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <SimpleGrid cols={{ base: 1, md: 3 }} spacing="lg" flex={1}>
        <Tile tone="dark" label={`Our word for ${sampleYear.year}`} isRaised h="100%">
          <Title order={1}>{sampleYear.word}</Title>
          <Text size="lg">{sampleYear.statement}</Text>
          <Box>
            <Tile tone="sun" label="Our guiding question">
              <Title order={3}>{sampleYear.question}</Title>
            </Tile>
          </Box>
          <Stack gap="xs" mt="auto">
            <Text kind="strong">How we decide</Text>
            <List spacing="xs">
              {sampleYear.decide.map((rule) => (
                <List.Item key={rule}>{rule}</List.Item>
              ))}
            </List>
          </Stack>
        </Tile>
        <Stack gap="lg" flex={1}>
          {sampleYear.pillars.map((pillar) => {
            const inPillar = goals.filter(
              (goal) => goal.pillar === pillar.name && goal.progress.kind !== 'group',
            );
            const open = inPillar.filter((goal) => goal.isParentsOnly !== true);
            const kept = inPillar.length - open.length;
            return (
              <Tile
                key={pillar.name}
                label={`${pillar.name} health`}
                hint={inPillar.length === 1 ? '1 goal' : `${inPillar.length} goals`}
                h="100%"
              >
                <Text>{pillar.meaning}</Text>
                <Group gap="xs" mt="auto">
                  {open.map((goal) => (
                    <Badge
                      key={goal.id}
                      size="lg"
                      tone={tones[goal.status]}
                      leftSection={
                        <Group gap={0} wrap="nowrap">
                          {samplePeople
                            .filter((person) => goal.ownerIds.includes(person.id))
                            .map((person) => (
                              <PersonAvatar
                                key={person.id}
                                name={person.name}
                                color={person.color}
                                size="sm"
                              />
                            ))}
                        </Group>
                      }
                    >
                      {goal.status === 'on-track'
                        ? goal.title
                        : `${goal.title} · ${words[goal.status]}`}
                    </Badge>
                  ))}
                </Group>
                {kept > 0 ? <Text tone="quiet">{`${kept} more behind the parent PIN`}</Text> : null}
              </Tile>
            );
          })}
        </Stack>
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
    </Screen>
  );
}
