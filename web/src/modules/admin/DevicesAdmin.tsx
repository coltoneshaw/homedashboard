import { Group, Stack } from '@mantine/core';
import { IconCopy, IconPencil, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { dayOf, whenWords } from '@/lib/dates';
import type { Device } from '@/lib/wire';
import { useNow, useSession } from '@/shared/board';
import {
  Badge,
  Button,
  Callout,
  ConfirmDialog,
  DataTable,
  Dialog,
  Form,
  Icon,
  IconButton,
  Panel,
  Text,
  Title,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useCopy } from '@/shared/ui/useCopy';
import { AddDeviceDialog } from './AddDeviceDialog';
import { useHousehold } from './useHousehold';
import {
  useDevices,
  useRenameDevice,
  useRevokeDevice,
  useRotateDevice,
  useUnlockDevicePin,
} from './useDevices';

interface NameDraft {
  name: string;
}

const nameFields: readonly FormField<NameDraft>[] = [
  { kind: 'text', key: 'name', label: 'Device name', isRequired: true },
];

const kindWords: Record<Device['kind'], string> = { wall: 'Wall', browser: 'Browser' };

interface Ask {
  what: 'revoke' | 'rotate' | 'unlock';
  device: Device;
}

const askLabel: Record<Ask['what'], string> = {
  revoke: 'Revoke',
  rotate: 'New link',
  unlock: 'Unlock PIN sign-in',
};

function askTitle({ what, device }: Ask): string {
  if (what === 'unlock') return `Unlock PIN sign-in on ${device.name}?`;
  return `${what === 'revoke' ? 'Revoke' : 'New link for'} ${device.name}?`;
}

/**
When PIN sign-in opens again on a screen, or nothing when it is open now. The
server sends the time only while a window is full, but a time that has already
passed means open too: the server has not read the row again yet, so the
screen would otherwise say locked until a time gone by. Today's time reads
"6:40 PM"; another day is month first, "Dec 24, 6:40 PM".
*/
function pinLockWords(
  until: string | null | undefined,
  now: { at: number; today: string; timezone: string },
): string | undefined {
  if (!until) return undefined;
  const at = Date.parse(until);
  if (Number.isNaN(at) || at <= now.at) return undefined;
  const words = whenWords(until, now.timezone);
  return dayOf(until, now.timezone) === now.today ? words.slice(words.indexOf(',') + 2) : words;
}

/**
Admin, Devices: the screens that are let in, and renaming, signing out and
re-linking them. What is said is said after the server answers.
*/
export function DevicesAdmin() {
  const devices = useDevices();
  const session = useSession();
  const household = useHousehold();
  const now = useNow();
  const unlock = useUnlockDevicePin();
  const revoke = useRevokeDevice();
  const rotate = useRotateDevice();
  const rename = useRenameDevice();
  const [asking, setAsking] = useState<Ask>();
  const [renaming, setRenaming] = useState<Device>();
  const [draft, setDraft] = useState<NameDraft>({ name: '' });
  const [isAdding, setIsAdding] = useState(false);
  const [done, setDone] = useState<string>();
  const [link, setLink] = useState<{ name: string; url: string }>();
  const timezone = household.data?.timezone ?? 'UTC';
  const thisScreen = session.data?.deviceId;
  const isBusy = revoke.isPending || rotate.isPending || unlock.isPending;
  const failure = revoke.error ?? rotate.error ?? unlock.error ?? undefined;

  const { isCopied, copy } = useCopy(link?.url ?? '');
  // The link is shown once: closing drops it from here and from the change.
  const closeLink = () => {
    setLink(undefined);
    rotate.reset();
  };

  const confirm = () => {
    if (!asking || isBusy) return;
    const { what, device } = asking;
    setDone(undefined);
    revoke.reset();
    rotate.reset();
    unlock.reset();
    if (what === 'unlock') {
      unlock.mutate(device.id, {
        onSuccess: () => {
          setDone(`PIN sign-in is open on ${device.name}.`);
        },
      });
    } else if (what === 'revoke') {
      revoke.mutate(device.id, {
        onSuccess: () => {
          setDone(`${device.name} is revoked.`);
        },
      });
    } else {
      rotate.mutate(device.id, {
        onSuccess: (answer) => {
          setLink({ name: device.name, url: answer.enrollUrl });
        },
      });
    }
  };

  let words = 'It signs out and has to be added again to get back in.';
  if (asking?.what === 'unlock') {
    words = 'Wrong PINs on it are forgotten, and PIN sign-in works there again.';
  } else if (asking?.what === 'rotate') {
    words =
      asking.device.id === thisScreen
        ? 'This is the screen you are on. It signs out now. Open the new link here to get back in.'
        : 'Its current token stops working. Open the new link on the screen to let it back in.';
  } else if (asking?.device.id === thisScreen) {
    words = 'This is the screen you are on. It signs out and has to be added again to get back in.';
  }

  return (
    <Stack gap="md">
      <Group justify="space-between" align="flex-start">
        <Stack gap={0}>
          <Title order={2}>Devices</Title>
          <Text tone="quiet">Each screen holds a token that lets it in.</Text>
        </Stack>
        <Button
          leftSection={<Icon of={IconPlus} size="sm" />}
          onClick={() => {
            setIsAdding(true);
          }}
        >
          Add a device
        </Button>
      </Group>

      {failure && (
        <Callout kind="error" title="Not done">
          {failure.message}
        </Callout>
      )}
      {done && !failure && <Callout kind="success" title={done} />}

      <QueryState query={devices} errorTitle="Could not load devices">
        {({ devices: rows }) => (
          <DataTable
            columns={[
              {
                header: 'Device',
                cell: (device) => (
                  <Group gap="xs" wrap="wrap">
                    <Text size="sm">{device.name}</Text>
                    {device.id === thisScreen && <Badge tone="good">This screen</Badge>}
                    {pinLockWords(device.pinLockedUntil, now) && (
                      <Badge tone="attention">
                        PIN sign-in locked until {pinLockWords(device.pinLockedUntil, now)}
                      </Badge>
                    )}
                  </Group>
                ),
              },
              { header: 'Kind', cell: (device) => kindWords[device.kind] },
              {
                header: 'Last seen',
                cell: (device) =>
                  device.lastSeenAt ? whenWords(device.lastSeenAt, timezone) : 'Never',
              },
            ]}
            rows={rows}
            rowKey={(device) => String(device.id)}
            minWidth={520}
            isStacking
            empty="Nothing here yet."
            isHoverable
            actions={(device) => (
              <>
                {pinLockWords(device.pinLockedUntil, now) && (
                  <Button
                    size="compact-sm"
                    kind="soft"
                    aria-label={`Unlock PIN sign-in on ${device.name}`}
                    disabled={isBusy}
                    onClick={() => {
                      setAsking({ what: 'unlock', device });
                    }}
                  >
                    Unlock PIN sign-in
                  </Button>
                )}
                <Button
                  size="compact-sm"
                  kind="soft"
                  aria-label={`New link for ${device.name}`}
                  disabled={isBusy}
                  onClick={() => {
                    setAsking({ what: 'rotate', device });
                  }}
                >
                  New link
                </Button>
                <Button
                  size="compact-sm"
                  kind="soft-danger"
                  aria-label={`Revoke ${device.name}`}
                  disabled={isBusy}
                  onClick={() => {
                    setAsking({ what: 'revoke', device });
                  }}
                >
                  Revoke
                </Button>
                <IconButton
                  kind="soft"
                  label={`Rename ${device.name}`}
                  icon={IconPencil}
                  onClick={() => {
                    setDraft({ name: device.name });
                    setRenaming(device);
                  }}
                />
              </>
            )}
          />
        )}
      </QueryState>

      <AddDeviceDialog
        opened={isAdding}
        onClose={() => {
          setIsAdding(false);
        }}
      />

      <Dialog
        opened={renaming !== undefined}
        onClose={() => {
          setRenaming(undefined);
        }}
        title={renaming ? `Rename ${renaming.name}` : 'Rename'}
      >
        {renaming && (
          <Form
            key={renaming.id}
            fields={nameFields}
            value={draft}
            onChange={setDraft}
            onSubmit={(value) => {
              if (rename.isPending) return;
              rename.mutate(
                { device: renaming, name: value.name.trim() },
                {
                  onSuccess: () => {
                    setRenaming(undefined);
                  },
                },
              );
            }}
            onCancel={() => {
              setRenaming(undefined);
            }}
            isBusy={rename.isPending}
            error={rename.error?.message}
          />
        )}
      </Dialog>

      <ConfirmDialog
        opened={asking !== undefined}
        onClose={() => {
          setAsking(undefined);
        }}
        title={asking ? askTitle(asking) : 'Revoke'}
        confirmLabel={asking ? askLabel[asking.what] : 'Revoke'}
        kind={asking?.what === 'unlock' ? 'primary' : 'danger'}
        onConfirm={confirm}
      >
        {words}
      </ConfirmDialog>

      <Dialog
        opened={link !== undefined}
        onClose={closeLink}
        title={link ? `New link for ${link.name}` : 'New link'}
      >
        <Stack gap="md">
          <Text>Open it on the screen. It works once.</Text>
          <Panel kind="outlined" p="xs">
            <Text
              size="sm"
              aria-label="Link"
              style={{ userSelect: 'all', whiteSpace: 'nowrap', overflowX: 'auto' }}
            >
              {link?.url}
            </Text>
          </Panel>
          <Group justify="flex-end">
            <Text size="sm" role="status" tone="quiet">
              {isCopied ? 'Copied' : ''}
            </Text>
            <Button
              leftSection={<Icon of={IconCopy} />}
              onClick={() => {
                if (link) void copy();
              }}
            >
              Copy link
            </Button>
            <Button kind="quiet" onClick={closeLink}>
              Close
            </Button>
          </Group>
        </Stack>
      </Dialog>
    </Stack>
  );
}
