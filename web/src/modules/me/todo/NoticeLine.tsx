import { Group, Stack } from '@mantine/core';
import type { TodoNotice } from '@/lib/wire';
import { Icon, Text } from '@/shared/ds';
import { noticeSource } from './sources';

/**
One notice on a person's list: not ticked here, it clears when what it is about is dealt with.
*/
export function NoticeLine({
  notice,
  detail = noticeSource.word,
}: {
  notice: TodoNotice;
  detail?: string;
}) {
  return (
    <Group gap="sm" wrap="nowrap" align="flex-start">
      <Stack gap={0} flex={1} miw={0}>
        <Text size="md" kind="strong">
          {notice.title}
        </Text>
        <Text size="sm" tone="quiet">
          {detail}
        </Text>
      </Stack>
      <Icon of={noticeSource.icon} size="sm" tone="quiet" />
    </Group>
  );
}
