import { Group, Stack } from '@mantine/core';
import type { TodoNotice } from '@/lib/wire';
import { useRegistry } from '@/shared/board';
import { Icon, Text } from '@/shared/ds';
import { noticeSource } from './sources';

/**
One notice on a person's list: not ticked here, it clears when what it is about is dealt with. Its
second line says where it came from (the module's name) and its own detail, in the tone of its level.
*/
export function NoticeLine({ notice }: { notice: TodoNotice }) {
  const from =
    useRegistry().modules.find((each) => each.id === notice.module)?.name ?? noticeSource.word;
  return (
    <Group gap="sm" wrap="nowrap" align="flex-start">
      <Stack gap={0} flex={1} miw={0}>
        <Text size="md" kind="strong">
          {notice.title}
        </Text>
        <Text size="sm" tone={notice.level}>
          {notice.detail === '' ? from : `${from} · ${notice.detail}`}
        </Text>
      </Stack>
      <Icon of={noticeSource.icon} size="sm" tone="quiet" />
    </Group>
  );
}
