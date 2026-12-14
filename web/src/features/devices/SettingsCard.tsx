import {
  Alert,
  Autocomplete,
  Button,
  Card,
  Group,
  NativeSelect,
  NumberInput,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import type { Settings, SettingsInput } from '@/lib/wire';
import { useSettings } from '@/shared/system/useSettings';
import { weekdayName } from '@/shared/time/format';
import { QueryState } from '@/shared/ui/QueryState';
import { useSettingsMutation } from './useSettingsMutation';

const WEEKDAYS = [1, 2, 3, 4, 5, 6, 7].map((day) => ({
  value: String(day),
  label: weekdayName(day),
}));

/**
The timezone names this browser knows, to suggest while typing. The server
decides what is a real zone; a browser too old to list them just gets no
suggestions.
*/
function timezones(): string[] {
  return typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];
}

/**
The household's settings: its timezone, the day of the weekly reset, when
dinner is, and how long a screen waits before it goes home.
*/
export function SettingsCard() {
  const settings = useSettings();
  return (
    <Card withBorder component="section" aria-labelledby="household-title">
      <Stack gap="sm">
        <div>
          <Title order={3} id="household-title">
            Household
          </Title>
          <Text c="dimmed" size="sm">
            What every screen goes by.
          </Text>
        </div>
        <QueryState query={settings} errorTitle="Could not load the settings">
          {(current) => <SettingsForm current={current} />}
        </QueryState>
      </Stack>
    </Card>
  );
}

interface SettingsFormProperties {
  current: Settings;
}

function SettingsForm({ current }: SettingsFormProperties) {
  const save = useSettingsMutation();
  // The settings, with the idle time as the number input holds it: '' while
  // someone retypes it.
  type SettingsFormValues = Omit<SettingsInput, 'idleSeconds'> & { idleSeconds: number | string };
  const form = useForm<SettingsFormValues>({
    initialValues: { ...current },
    validate: {
      timezone: (value) => (value.trim() === '' ? 'Pick a timezone' : null),
      dinnerTime: (value) =>
        /^([01]\d|2[0-3]):[0-5]\d$/.test(value) ? null : 'A time, such as 18:00',
      idleSeconds: (value) =>
        typeof value === 'number' && value >= 15 && value <= 3600
          ? null
          : 'Between 15 and 3600 seconds',
    },
  });

  return (
    <form
      onSubmit={form.onSubmit((values) => {
        save.mutate(
          {
            ...values,
            timezone: values.timezone.trim(),
            idleSeconds: Number(values.idleSeconds),
          },
          {
            onSuccess: (saved) => {
              form.setValues({ ...saved });
              form.resetDirty({ ...saved });
            },
          },
        );
      })}
      noValidate
    >
      <Stack gap="sm">
        {save.isError && (
          <Alert color="red" title="Could not save" role="alert">
            {save.error.message}
          </Alert>
        )}
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <Autocomplete
            label="Timezone"
            description="Such as America/Chicago"
            data={timezones()}
            limit={20}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            {...form.getInputProps('timezone')}
          />
          <NativeSelect
            label="Weekly reset day"
            description="The day the family sits down for the reset"
            data={WEEKDAYS}
            value={String(form.values.resetWeekday)}
            onChange={(event) => {
              form.setFieldValue('resetWeekday', Number(event.currentTarget.value));
            }}
          />
          <TextInput
            label="Dinner time"
            description="When dinner is on the table"
            type="time"
            {...form.getInputProps('dinnerTime')}
          />
          <NumberInput
            label="Idle time, in seconds"
            description="How long without a touch before a screen locks and goes home. A screen can have its own"
            min={15}
            max={3600}
            allowDecimal={false}
            allowNegative={false}
            {...form.getInputProps('idleSeconds')}
          />
        </SimpleGrid>
        <Group justify="flex-end" gap="sm">
          {save.isSuccess && !form.isDirty() && (
            <Text c="teal" size="sm" role="status">
              Saved
            </Text>
          )}
          <Button type="submit" loading={save.isPending} disabled={!form.isDirty()}>
            Save settings
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
