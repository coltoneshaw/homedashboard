import { Checkbox, Group, Input, Stack } from '@mantine/core';
import { useId } from 'react';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { Panel } from './Panel';
import { Text } from './Text';
import type { ChoicesField } from './formFields';
import { groupsOf, offeredOf } from './formRules';

interface ChoicesInputProperties {
  field: Omit<ChoicesField<unknown>, 'key' | 'isShown'>;
  value: unknown;
  error: string | undefined;
  write: (next: readonly string[]) => void;
}

export function ChoicesInput({ field, value, error, write }: ChoicesInputProperties) {
  const headingId = useId();
  const picked = offeredOf(field.options, value);
  const toggle = (choice: string) => {
    const next = picked.includes(choice)
      ? picked.filter((each) => each !== choice)
      : [...picked, choice];
    write(offeredOf(field.options, next));
  };
  return (
    <Input.Wrapper
      label={field.label}
      description={field.description}
      required={field.isRequired === true}
      error={error}
    >
      {field.options.length === 0 ? (
        <Text size="sm" tone="quiet" mt="xs">
          Nothing to choose from yet.
        </Text>
      ) : (
        // Every choice at its full height: the form or its dialog scrolls, never the list
        // inside it, so a finger on the list moves the page.
        <Stack gap="sm" mt="xs" role="group" aria-label={field.label}>
          {groupsOf(field.options).map((group, index) => (
            <Stack
              key={group.heading ?? ''}
              gap="xs"
              {...(group.heading !== undefined && {
                role: 'group',
                'aria-labelledby': `${headingId}-${String(index)}`,
              })}
            >
              {group.heading === undefined ? null : (
                <Text kind="label" size="sm" id={`${headingId}-${String(index)}`}>
                  {group.heading}
                </Text>
              )}
              {group.options.map((option) => {
                const isPicked = picked.includes(option.value);
                return (
                  <Panel
                    key={option.value}
                    component="button"
                    type="button"
                    kind={isPicked ? 'accent' : 'outlined'}
                    p="xs"
                    className={pick(press, 'tall')}
                    role="checkbox"
                    aria-checked={isPicked}
                    onClick={() => {
                      toggle(option.value);
                    }}
                  >
                    <Group gap="sm" wrap="nowrap">
                      <Checkbox.Indicator checked={isPicked} radius="xs" />
                      <Text kind={isPicked ? 'strong' : 'body'} flex={1} ta="start">
                        {option.label}
                      </Text>
                    </Group>
                  </Panel>
                );
              })}
            </Stack>
          ))}
        </Stack>
      )}
    </Input.Wrapper>
  );
}
