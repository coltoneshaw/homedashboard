import { Group, Stack } from '@mantine/core';
import {
  Badge,
  Button,
  Icon,
  type IconPicture,
  PersonAvatar,
  Panel,
  pick,
  ReadWords,
  Text,
  Title,
} from '@/shared/ds';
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
  when?: string | undefined;
  /**
  The picture of the module it comes from, drawn where a person's face would be.
  */
  icon?: IconPicture | undefined;
  /**
  A count of things it stands for, beside the time.
  */
  count?: number | undefined;
  /**
  Tapping the card does this. Left out, the card is not a button.
  */
  onOpen?: (() => void) | undefined;
  /**
  False when it cannot be taken down here: a count stays until it is dealt with.
  */
  canGotIt?: boolean | undefined;
  /**
  The words on the button that clears the row when they are not "Got it".
  */
  gotItLabel?: string | undefined;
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
  /**
  The number the header says, when it is not the number of rows (a row can stand for several).
  */
  total?: number | undefined;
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
  total = items.length,
  onGotIt,
}: NotificationPanelProperties) {
  const count = total;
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
              {item.icon ? <Icon of={item.icon} size="lg" tone="active" /> : null}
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
                {item.count === undefined ? null : (
                  <Badge tone="attention">{String(item.count)}</Badge>
                )}
                <When item={item} />
                {item.onOpen ? (
                  <Button kind="quiet" aria-label={`Open: ${item.title}`} onClick={item.onOpen}>
                    Open
                  </Button>
                ) : null}
                {item.canGotIt === false ? null : (
                  <Button
                    kind={item.isSoon ? 'primary' : 'quiet'}
                    aria-label={`${item.gotItLabel ?? 'Got it'}: ${item.title}`}
                    onClick={() => {
                      onGotIt(item.key);
                    }}
                  >
                    {item.gotItLabel ?? 'Got it'}
                  </Button>
                )}
              </Stack>
            </Group>
          </Panel>
        ))}
      </Stack>
    </Stack>
  );
}

function When({ item }: { item: NotificationItem }) {
  if (item.when === undefined) return null;
  if (item.isSoon) return <Badge tone="attention">{item.when}</Badge>;
  return (
    <Text size="sm" tone="quiet">
      {item.when}
    </Text>
  );
}
