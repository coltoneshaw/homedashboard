import { Callout } from './Callout';

interface FailCalloutProperties {
  /**
  What went wrong: a change's error, or the server's sentence. Nothing, or an
  empty sentence, draws nothing.
  */
  error: Error | string | null | undefined;
}

/**
The one message for a change that did not happen: "That did not work", with
the server's sentence under it. Only the sentence is shown, never a stack or
a status code. Without a sentence, the title alone.
*/
export function FailCallout({ error }: FailCalloutProperties) {
  if (error === null || error === undefined || error === '') return null;
  const sentence = typeof error === 'string' ? error : error.message;
  return (
    <Callout kind="error" title="That did not work">
      {sentence === '' ? null : sentence}
    </Callout>
  );
}
