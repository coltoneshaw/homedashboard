import { IconCake, IconHeart, IconStar } from '@tabler/icons-react';
import { Group, Stack } from '@mantine/core';
import { useNow } from '@/shared/board';
import { Badge, Button, Dialog, Icon, Text, Title } from '@/shared/ds';
import type { PeopleContact } from '@/lib/wire';
import { ageWords, awayWords, comingOf, dayWords, kindWords } from './peopleWords';

export const KIND_ICONS = { birthday: IconCake, anniversary: IconHeart, other: IconStar } as const;

interface PersonDialogProperties {
  person: PeopleContact;
  /**
  Given only to a parent: opens the edit form.
  */
  onEdit?: () => void;
  onClose: () => void;
}

/**
A person opened from the list: who they are and each date with how far off it is.
*/
export function PersonDialog({ person, onEdit, onClose }: PersonDialogProperties) {
  const { today } = useNow();
  return (
    <Dialog opened onClose={onClose} title={person.name} centered size="lg">
      <Stack gap="lg">
        <Group justify="space-between">
          <Text size="lg" tone="quiet">
            {person.who ?? ''}
          </Text>
          {person.isParentsOnly ? <Badge tone="plain">Parents only</Badge> : null}
        </Group>
        <Stack gap="sm">
          <Title order={4}>Dates</Title>
          {person.dates.length === 0 ? <Text tone="quiet">No dates yet</Text> : null}
          {person.dates.map((date) => {
            const coming = comingOf(date, today);
            const age = ageWords(date.kind, coming.years);
            return (
              <Group key={date.id} justify="space-between" wrap="nowrap">
                <Group gap="sm" wrap="nowrap">
                  <Icon of={KIND_ICONS[date.kind]} size="md" />
                  <Stack gap={0}>
                    <Text kind="strong" size="lg">
                      {kindWords(date)}
                    </Text>
                    <Text size="md" tone="quiet">
                      {dayWords(date, true)}
                    </Text>
                  </Stack>
                </Group>
                <Stack gap={0} align="flex-end">
                  <Text kind="strong" size="lg">
                    {awayWords(coming.daysAway)}
                  </Text>
                  {age === undefined ? null : (
                    <Text size="md" tone="quiet">
                      {age}
                    </Text>
                  )}
                </Stack>
              </Group>
            );
          })}
        </Stack>
        <Group justify="flex-end">
          {onEdit === undefined ? null : (
            <Button kind="quiet" onClick={onEdit}>
              Edit
            </Button>
          )}
          <Button onClick={onClose}>Close</Button>
        </Group>
      </Stack>
    </Dialog>
  );
}
