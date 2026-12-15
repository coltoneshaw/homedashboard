import { Group, Progress, Stack, Text, Title } from '@mantine/core';
import { Badge, PersonAvatar, Tile } from '@/shared/ds';
import { useChores } from './choresStore';

/**
How the week's jobs went: how many are done, the stars that earned, and each person's share.
*/
export function WeekTile() {
  const { people } = useChores();
  const rows = people.map((person) => {
    const jobs = [...person.weekly, ...person.monthly];
    const finished = jobs.filter((job) => job.isDone);
    return {
      ...person,
      total: jobs.length,
      done: finished.length,
      stars: finished.reduce((sum, job) => sum + job.stars, 0),
    };
  });
  const total = rows.reduce((sum, person) => sum + person.total, 0);
  const done = rows.reduce((sum, person) => sum + person.done, 0);
  const stars = rows.reduce((sum, person) => sum + person.stars, 0);
  return (
    <Tile label="Jobs this week">
      <Group align="baseline" gap="sm">
        <Title order={1}>{`${done} of ${total}`}</Title>
        <Text size="lg" fw={700}>
          jobs done
        </Text>
      </Group>
      <Badge tone="family" size="lg">{`${stars} stars added to the bank`}</Badge>
      <Stack gap="md" mt="md">
        {rows.map((person) => (
          <Group key={person.id} wrap="nowrap" gap="md">
            <PersonAvatar name={person.name} color={person.color} size="md" />
            <Text fw={700} w="6em">
              {person.name}
            </Text>
            <Progress
              flex={1}
              size="xl"
              value={(person.done / person.total) * 100}
              color={person.color}
              aria-label={`${person.name}: ${person.done} of ${person.total} jobs done`}
            />
            <Text fw={700}>{`${person.done}/${person.total}`}</Text>
          </Group>
        ))}
      </Stack>
    </Tile>
  );
}
