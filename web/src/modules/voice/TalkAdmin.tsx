import { Link } from 'react-router';
import { Callout, Text, TextLink, Title } from '@/shared/ds';

/**
Admin, Talk: where hearing is set up. A screen that is not a secure context cannot open a
microphone, so Talk never shows there; this says why.
*/
export function TalkAdmin() {
  return (
    <>
      <Title order={3}>Talk</Title>
      {globalThis.isSecureContext ? null : (
        <Callout kind="attention" title="Talk needs https on this screen." />
      )}
      <Text>
        Hearing is set up in{' '}
        <TextLink component={Link} to="/admin/integrations" size="sm">
          Admin, Integrations
        </TextLink>
        .
      </Text>
    </>
  );
}
