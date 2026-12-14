import { Alert, Button, Code, CopyButton, Group, Stack, Text } from '@mantine/core';
import type { DeviceCreated } from '@/lib/wire';
import { QrCode } from '@/shared/ui/QrCode';

interface EnrollLinkProperties {
  created: DeviceCreated;
  onDone: () => void;
}

/**
The enrol link of a screen that was just added or given a new link, as a QR
code to scan and as text to copy. It is the only time it is shown: the server
keeps a hash of the token, not the token.
*/
export function EnrollLink({ created, onDone }: EnrollLinkProperties) {
  const { device, enrollUrl } = created;
  return (
    <Stack gap="sm" align="center">
      <Text ta="center">
        Open this link on <strong>{device.name}</strong>, or scan the code with it.
      </Text>
      <QrCode value={enrollUrl} label={`Enrol link for ${device.name}`} size={240} />
      <Code block style={{ wordBreak: 'break-all', whiteSpace: 'pre-wrap' }} w="100%">
        {enrollUrl}
      </Code>
      <Alert color="yellow" w="100%">
        This link is shown once. If it is lost, make a new one from the list.
      </Alert>
      <Group justify="flex-end" w="100%">
        <CopyButton value={enrollUrl}>
          {({ copied, copy }) => (
            <Button variant="default" onClick={copy}>
              {copied ? 'Copied' : 'Copy the link'}
            </Button>
          )}
        </CopyButton>
        <Button onClick={onDone}>Done</Button>
      </Group>
    </Stack>
  );
}
