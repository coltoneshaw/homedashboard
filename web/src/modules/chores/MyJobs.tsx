import { Group, Stack, Text, Title } from '@mantine/core';
import { Badge, StarRow, TickRow, Tile } from '@/shared/ds';

interface Job {
  id: string;
  title: string;
  stars: number;
  isDone: boolean;
}

interface MyJobsProperties {
  color: string;
  weekly: readonly Job[];
  monthly: readonly Job[];
  onToggle: (id: string, isDone: boolean) => void;
}

function JobRows({
  label,
  jobs,
  onToggle,
}: {
  label: string;
  jobs: readonly Job[];
  onToggle: MyJobsProperties['onToggle'];
}) {
  if (jobs.length === 0) return null;
  return (
    <Stack gap="xs">
      <Text variant="label">{label}</Text>
      {jobs.map((job) => (
        <TickRow
          key={job.id}
          label={job.title}
          isDone={job.isDone}
          size="lg"
          onChange={(isDone) => {
            onToggle(job.id, isDone);
          }}
          aside={<Badge tone="family" size="lg">{`${job.stars} ★`}</Badge>}
        />
      ))}
    </Stack>
  );
}

/**
One person's chores on their own colour: this week's, then this month's. A tap counts straight away.
*/
export function MyJobs({ color, weekly, monthly, onToggle }: MyJobsProperties) {
  const left = [...weekly, ...monthly].filter((job) => !job.isDone).length;
  return (
    <Tile color={color} name="My jobs">
      <Group justify="space-between" wrap="nowrap">
        <Text variant="label">My jobs</Text>
        <Text size="sm" fw={700}>
          {left === 0 ? 'All done' : `${left} to go`}
        </Text>
      </Group>
      <Stack gap="md" flex={1} justify="space-evenly">
        <JobRows label="This week" jobs={weekly} onToggle={onToggle} />
        <JobRows label="This month" jobs={monthly} onToggle={onToggle} />
      </Stack>
    </Tile>
  );
}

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
export function MyStars({ label, color, earned, total }: MyStarsProperties) {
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
