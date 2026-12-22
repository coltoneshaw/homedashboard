import { Group, Stack } from '@mantine/core';
import { StarRow, Text, Tile, Title } from '@/shared/ds';
import { useMine } from './useMine';

interface MyStarsProperties {
  label: string;
  color: string;
  /**
  Stars earned so far, and how many there are to earn.
  */
  earned: number;
  total: number;
}

/**
The stars one person has earned from their jobs, in their colour.
*/
function MyStars({ label, color, earned, total }: MyStarsProperties) {
  return (
    <Tile tone="sun" label={label}>
      <Group gap="md" align="center" wrap="nowrap">
        <Title order={1}>{earned}</Title>
        <Stack gap={0}>
          <Title order={3}>{earned === 1 ? 'star' : 'stars'}</Title>
          <Text>
            {earned >= total ? 'Every job done' : `${total - earned} more to earn from my jobs`}
          </Text>
        </Stack>
      </Group>
      <StarRow earned={Array.from({ length: earned }, () => color)} total={total} />
    </Tile>
  );
}

/**
The stars one person has earned from their jobs, on their own board.
*/
export function MyStarsTile() {
  const found = useMine();
  if (!found) return null;
  const { mine, who } = found;
  const jobs = [...mine.weekly, ...mine.monthly];
  return (
    <MyStars
      label={who.isKid ? 'Stars I earned this week' : 'My stars this week'}
      color={mine.color}
      earned={jobs.filter((job) => job.isDone).reduce((sum, job) => sum + job.stars, 0)}
      total={jobs.reduce((sum, job) => sum + job.stars, 0)}
    />
  );
}
