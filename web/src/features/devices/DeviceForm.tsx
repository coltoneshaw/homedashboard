import {
  Alert,
  Button,
  Group,
  NativeSelect,
  NumberInput,
  Stack,
  Switch,
  TextInput,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import type { Device, DeviceCreated, DeviceInput } from '@/lib/wire';
import { COLOR_SCHEMES, DEVICE_KINDS, LAYOUT_MODES } from './labels';
import { useCreateDevice, useUpdateDevice } from './useDevices';

interface DeviceFormValues {
  name: string;
  kind: Device['kind'];
  layoutMode: Device['layoutMode'];
  colorScheme: Device['colorScheme'];
  usesHouseholdIdle: boolean;
  // A number input is empty while someone retypes it, so it holds '' as well.
  idleSeconds: number | string;
}

function toInput(values: DeviceFormValues): DeviceInput {
  return {
    name: values.name.trim(),
    kind: values.kind,
    layoutMode: values.layoutMode,
    colorScheme: values.colorScheme,
    // Left out to use the household's time.
    ...(!values.usesHouseholdIdle && { idleSeconds: Number(values.idleSeconds) }),
  };
}

interface DeviceFormProperties {
  /**
  The screen to change; left out to add one.
  */
  device?: Device | undefined;
  /**
  The household's idle time, in seconds: what a screen uses without its own.
  */
  householdIdleSeconds: number;
  /**
  Called with the new screen and its enrol link after adding one.
  */
  onCreated: (created: DeviceCreated) => void;
  onDone: () => void;
}

/**
The form for adding or changing a screen: its name, whether it is the shared
wall or someone's own phone or laptop, and how it lays out, colours and goes
home.
*/
export function DeviceForm({
  device,
  householdIdleSeconds,
  onCreated,
  onDone,
}: DeviceFormProperties) {
  const create = useCreateDevice();
  const update = useUpdateDevice();
  const form = useForm<DeviceFormValues>({
    initialValues: {
      name: device?.name ?? '',
      kind: device?.kind ?? 'browser',
      layoutMode: device?.layoutMode ?? 'auto',
      colorScheme: device?.colorScheme ?? 'auto',
      usesHouseholdIdle: device?.idleSeconds === undefined,
      idleSeconds: device?.idleSeconds ?? householdIdleSeconds,
    },
    validate: {
      name: (value) => {
        const name = value.trim();
        if (name === '') return 'Give it a name';
        return name.length > 60 ? 'At most 60 characters' : null;
      },
      idleSeconds: (value, values) =>
        values.usesHouseholdIdle || (typeof value === 'number' && value >= 15 && value <= 3600)
          ? null
          : 'Between 15 and 3600 seconds',
    },
  });

  const saving = device === undefined ? create : update;
  const submit = form.onSubmit((values) => {
    const input = toInput(values);
    if (device === undefined) create.mutate(input, { onSuccess: onCreated });
    else update.mutate({ id: device.id, input }, { onSuccess: onDone });
  });

  return (
    <form onSubmit={submit} noValidate>
      <Stack gap="sm">
        {saving.isError && (
          <Alert color="red" title="Could not save" role="alert">
            {saving.error.message}
          </Alert>
        )}
        <TextInput
          label="Name"
          description="Such as Kitchen tablet"
          required
          maxLength={60}
          {...form.getInputProps('name')}
        />
        <NativeSelect
          label="Kind"
          description="The wall is the shared screen: it goes back to Today by itself. A phone or laptop stays where it is"
          data={DEVICE_KINDS}
          {...form.getInputProps('kind')}
        />
        <Group grow align="flex-start">
          <NativeSelect
            label="Layout"
            description="Automatic picks by screen size"
            data={LAYOUT_MODES}
            {...form.getInputProps('layoutMode')}
          />
          <NativeSelect
            label="Colours"
            description="Automatic follows the device"
            data={COLOR_SCHEMES}
            {...form.getInputProps('colorScheme')}
          />
        </Group>
        <Switch
          label={`Use the household idle time (${householdIdleSeconds} seconds)`}
          {...form.getInputProps('usesHouseholdIdle', { type: 'checkbox' })}
        />
        {!form.values.usesHouseholdIdle && (
          <NumberInput
            label="Idle time, in seconds"
            description="How long without a touch before it locks and goes home"
            min={15}
            max={3600}
            allowDecimal={false}
            allowNegative={false}
            {...form.getInputProps('idleSeconds')}
          />
        )}
        <Group justify="flex-end">
          <Button variant="default" onClick={onDone}>
            Cancel
          </Button>
          <Button type="submit" loading={saving.isPending}>
            {device === undefined ? 'Add screen' : 'Save'}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
