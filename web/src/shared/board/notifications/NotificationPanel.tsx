import { Group, Stack } from '@mantine/core';
import { Badge, Button, PersonAvatar, Panel, pick, ReadWords, Text, Title } from '@/shared/ds';
import classes from './NotificationPanel.module.css';

/**
One thing in the panel: who it is for, what it is, when, and what to do about it.
*/
export interface NotificationItem {
  key: string;
  title: string;
  /**
  The line under the title, such as "Jo · 4:00 pm".
  */
  detail: string;
  /**
  A line in the attention tone, such as "Leave by 3:50 pm".
  */
  action?: string | undefined;
  /**
  How far off it is, such as "In 12 min".
  */
  when: string;
  /**
  Close enough to need the eye: a coral edge, a coral badge and the filled button.
  */
  isSoon: boolean;
  person?: { name: string; color: string } | undefined;
  /**
  What Read to me says for the card.
  */
  says: string;
}

interface NotificationPanelProperties {
  title: string;
  items: readonly NotificationItem[];
  /**
  The line when there is nothing.
  */
  empty: string;
  /**
  The count word, "things" for the panel's right side.
  */
  noun: { one: string; many: string };
  onGotIt: (key: string) => void;
}

/**
A reusable panel of what wants the family's attention soon, soonest first. It draws the list it is
given and says nothing about where the list comes from.
*/
export function NotificationPanel({
  title,
  items,
  empty,
  noun,
  onGotIt,
}: NotificationPanelProperties) {
  const count = items.length;
  return (
    <Stack gap="sm">
      <Group justify="space-between">
        <Title order={4}>{title}</Title>
        {count > 0 ? (
          <Text size="sm" tone="quiet">
            {`${String(count)} ${count === 1 ? noun.one : noun.many}`}
          </Text>
        ) : null}
      </Group>
      {count === 0 ? <Text tone="quiet">{empty}</Text> : null}
      <Stack gap="sm" role="list" aria-label={title}>
        {items.map((item) => (
          <Panel
            key={item.key}
            kind="outlined"
            p="sm"
            role="listitem"
            className={pick(classes, 'item')}
            data-soon={item.isSoon || undefined}
          >
            <Group wrap="nowrap" gap="sm" align="center">
              {item.person ? (
                <PersonAvatar name={item.person.name} color={item.person.color} size="md" />
              ) : null}
              <Stack gap={0} miw={0} flex={1}>
                <ReadWords says={item.says} name={item.title}>
                  <Text kind="strong" truncate="end">
                    {item.title}
                  </Text>
                  <Text size="sm">{item.detail}</Text>
                  {item.action ? (
                    <Text size="sm" kind="strong" tone="attention">
                      {item.action}
                    </Text>
                  ) : null}
                </ReadWords>
              </Stack>
              <Stack gap="xs" align="flex-end" flex="none">
                {item.isSoon ? (
                  <Badge tone="attention">{item.when}</Badge>
                ) : (
                  <Text size="sm" tone="quiet">
                    {item.when}
                  </Text>
                )}
                <Button
                  kind={item.isSoon ? 'primary' : 'quiet'}
                  aria-label={`Got it: ${item.title}`}
                  onClick={() => {
                    onGotIt(item.key);
                  }}
                >
                  Got it
                </Button>
              </Stack>
            </Group>
          </Panel>
        ))}
      </Stack>
    </Stack>
  );
}
