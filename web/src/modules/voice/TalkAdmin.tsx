import { Stack } from '@mantine/core';
import { Link } from 'react-router';
import { SectionHeader } from '@/shared/admin';
import { Callout, TextLink } from '@/shared/ds';

/**
Admin, Talk: where hearing is set up. A screen that is not a secure context cannot open a
microphone, so Talk never shows there; this says why.
*/
export function TalkAdmin() {
  return (
    <Stack gap="md">
      <SectionHeader
        title="Talk"
        about={
          <>
            Hearing is set up in{' '}
            <TextLink component={Link} to="/admin/integrations" size="sm">
              Admin, Integrations
            </TextLink>
            .
          </>
        }
      />
      {globalThis.isSecureContext ? null : (
        <Callout kind="attention" title="Talk needs https on this screen" />
      )}
    </Stack>
  );
}
