import { Stack } from '@mantine/core';
import { pick, Text } from '@/shared/ds';
import classes from './GroupList.module.css';

/**
The list drawing of a goal with no steps to list: there is nothing under it yet.
*/
export function GroupList() {
  return (
    <Stack gap="xs" className={pick(classes, 'list')}>
      <Text tone="quiet">Nothing under it yet</Text>
    </Stack>
  );
}
