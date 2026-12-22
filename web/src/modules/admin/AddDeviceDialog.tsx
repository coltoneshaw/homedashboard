import { Group, Stack } from '@mantine/core';
import { IconAlertTriangle, IconCircleCheck, IconDeviceTablet } from '@tabler/icons-react';
import { useState } from 'react';
import { ApiError } from '@/lib/api';
import type { DeviceClaimPreview } from '@/lib/wire';
import { useNow } from '@/shared/board';
import { Badge, Button, Callout, Dialog, Form, Icon, Panel, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useCheckClaim, useClaimDevice } from './useClaimDevice';

const TOO_MANY = 429;
const MINUTE = 60_000;

interface CodeDraft {
  code: string;
}

interface NameDraft {
  name: string;
  kind: string;
}

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'code', label: 'Code on the screen', isRequired: true },
];

const nameFields: readonly FormField<NameDraft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
  {
    kind: 'select',
    key: 'kind',
    label: 'Kind',
    options: [
      { value: 'wall', label: 'Wall' },
      { value: 'browser', label: 'Browser' },
    ],
  },
];

/**
A refusal in plain words. The server's one 404 already says what to do; a 429
says how long to wait.
*/
function refusal(error: Error): string {
  if (error instanceof ApiError && error.status === TOO_MANY) {
    const seconds = error.retryAfterSeconds;
    return seconds === undefined
      ? 'Too many tries. Try again in a few minutes.'
      : `Too many tries. Try again in ${String(Math.max(1, Math.ceil(seconds / 60)))} min.`;
  }
  return error.message;
}

function askedAgo(ms: number): string {
  return ms < MINUTE ? 'Asked just now' : `Asked ${String(Math.floor(ms / MINUTE))} min ago`;
}

/**
Which browser asked, and when: what a parent checks before the screen is theirs.
*/
function Asker({ preview }: { preview: DeviceClaimPreview }) {
  const now = useNow();
  return (
    <Panel kind="outlined" p="md">
      <Group gap="md" wrap="nowrap" align="flex-start">
        <Icon of={IconDeviceTablet} size="lg" tone="quiet" />
        <Stack gap="xs" style={{ flex: 1 }}>
          <Text kind="strong">{preview.browser}</Text>
          <Text size="sm" tone="quiet">
            {askedAgo(now.at - Date.parse(preview.askedAt))}
          </Text>
        </Stack>
        {preview.sameNetwork ? (
          <Badge tone="good">Your network</Badge>
        ) : (
          <Badge tone="urgent">Other network</Badge>
        )}
      </Group>
    </Panel>
  );
}

/**
Admin, Devices, Add a device: type the code a screen shows, see which browser
asked, name it and say whether it is a wall or a browser.
*/
export function AddDeviceDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const check = useCheckClaim();
  const claim = useClaimDevice();
  const [code, setCode] = useState<CodeDraft>({ code: '' });
  const [preview, setPreview] = useState<DeviceClaimPreview>();
  const [named, setNamed] = useState<NameDraft>({ name: '', kind: 'wall' });
  const [added, setAdded] = useState<string>();

  const close = () => {
    setCode({ code: '' });
    setPreview(undefined);
    setNamed({ name: '', kind: 'wall' });
    setAdded(undefined);
    check.reset();
    claim.reset();
    onClose();
  };

  let step;
  if (added !== undefined) {
    step = (
      <Stack align="center" gap="md" py="md">
        <Icon of={IconCircleCheck} size="xl" tone="active" />
        <Text size="lg" kind="strong">
          {added} added
        </Text>
        <Button onClick={close}>Close</Button>
      </Stack>
    );
  } else if (preview === undefined) {
    step = (
      <Form
        fields={codeFields}
        value={code}
        onChange={setCode}
        onSubmit={(draft) => {
          if (check.isPending) return;
          check.mutate(draft.code, { onSuccess: setPreview });
        }}
        onCancel={close}
        submitLabel="Next"
        isBusy={check.isPending}
        error={check.error ? refusal(check.error) : undefined}
      />
    );
  } else {
    step = (
      <Stack gap="md">
        <Asker preview={preview} />
        {preview.sameNetwork ? null : (
          <Callout
            kind="attention"
            title="Not on your network"
            icon={<Icon of={IconAlertTriangle} />}
          >
            Add it only if you can see the screen.
          </Callout>
        )}
        <Form
          fields={nameFields}
          value={named}
          onChange={setNamed}
          onSubmit={(draft) => {
            if (claim.isPending || claim.isSuccess) return;
            claim.mutate(
              {
                code: code.code,
                name: draft.name,
                kind: draft.kind === 'browser' ? 'browser' : 'wall',
              },
              {
                onSuccess: (device) => {
                  setAdded(device.name);
                },
              },
            );
          }}
          onCancel={close}
          submitLabel={preview.sameNetwork ? 'Add' : 'Add anyway'}
          isBusy={claim.isPending || claim.isSuccess}
          error={claim.error ? refusal(claim.error) : undefined}
        />
      </Stack>
    );
  }

  return (
    <Dialog
      opened={opened}
      onClose={() => {
        // A tap past the edge while the answer is on its way must not hide it.
        if (!check.isPending && !claim.isPending) close();
      }}
      title={added === undefined ? 'Add a device' : undefined}
      centered
      size="md"
    >
      {step}
    </Dialog>
  );
}
