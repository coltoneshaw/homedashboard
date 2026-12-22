import { Group, Stack } from '@mantine/core';
import { Badge, Text, TickRow, Tile } from '@/shared/ds';
import { useMine } from './useMine';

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
      <Text kind="label">{label}</Text>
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
function MyJobs({ color, weekly, monthly, onToggle }: MyJobsProperties) {
  const left = [...weekly, ...monthly].filter((job) => !job.isDone).length;
  return (
    <Tile color={color} name="My jobs">
      <Group justify="space-between" wrap="nowrap">
        <Text kind="label">My jobs</Text>
        <Text size="sm" kind="strong">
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

/**
One person's jobs on their own board.
*/
export function MyJobsTile() {
  const found = useMine();
  if (!found) return null;
  const { mine, toggle } = found;
  return (
    <MyJobs color={mine.color} weekly={mine.weekly} monthly={mine.monthly} onToggle={toggle} />
  );
}
