/**
How an integration, or one person's connection to it, stands: the words and
how loud to say them.
*/
export const stateWords = {
  planned: { words: 'Planned', tone: 'plain' },
  needs_setup: { words: 'Needs setting up', tone: 'attention' },
  needs_connecting: { words: 'Needs connecting', tone: 'attention' },
  ready: { words: 'Not tried yet', tone: 'plain' },
  connected: { words: 'Connected', tone: 'good' },
  failing: { words: 'Not answering', tone: 'urgent' },
  needs_choice: { words: 'Needs a choice', tone: 'attention' },
} as const;

/**
Why connecting cannot work yet, and what to set first.
*/
export const cannotConnectWords = {
  no_seal_key: 'Set INTEGRATIONS_SEAL_KEY on the server, then restart it.',
  no_public_url: 'Set PUBLIC_URL on the server to the address this site opens at.',
  public_url_not_https: 'This service takes only https. Set PUBLIC_URL to an https address.',
  missing_client: 'Type the client id and client secret under Keys.',
} as const;

/**
How connecting ended, as the browser comes back from the other system.
*/
export const connectWords = {
  done: { kind: 'success', title: 'Connected.' },
  denied: { kind: 'attention', title: 'Sign-in was refused.' },
  expired: { kind: 'attention', title: 'That took too long. Try again.' },
  failed: { kind: 'error', title: 'Could not connect.' },
} as const;

/**
What a failed try needs done, by what sort of failure it was.
*/
export function toDoAfter(
  kind: 'wrong_key' | 'missing_permission' | 'unreachable',
  missing: string,
) {
  if (kind === 'wrong_key')
    return 'The key was refused. Type it again under Keys, or connect again.';
  if (kind === 'missing_permission') {
    return missing === ''
      ? 'The key works but is not allowed to do this. Give it more permission.'
      : `The key works but is not allowed to do this. Give it ${missing}.`;
  }
  return 'It did not answer. Check the address and that the service is running.';
}

/**
What one test of the connection found.
*/
export function testWords(
  state:
    | 'connected'
    | 'not_set_up'
    | 'wrong_key'
    | 'missing_permission'
    | 'unreachable'
    | 'needs_choice',
  missing = '',
) {
  const words = {
    connected: { tone: 'success', words: 'Answered.' },
    not_set_up: { tone: 'attention', words: 'Not set up yet. Set the address and keys first.' },
    wrong_key: { tone: 'error', words: toDoAfter('wrong_key', '') },
    missing_permission: { tone: 'error', words: toDoAfter('missing_permission', missing) },
    unreachable: { tone: 'error', words: toDoAfter('unreachable', '') },
    needs_choice: { tone: 'attention', words: 'Connected. Pick one to finish.' },
  } as const;
  return words[state];
}

/**
What a key held by the server's environment says, with no variable name.
*/
export const environmentWords = 'Set on the server. It cannot be changed here.';

/**
Said once on a card when keys cannot be typed because the server has no seal
key. The server sends no sentence for this, so these are the words.
*/
export const noTypingWords = 'Keys cannot be typed on this server yet.';

/**
True for a key that cannot be typed because the server has no seal key. The
one place that compares the server's reason, so a change of its spelling is
one line.
*/
export function isSealKeyMissing(secret: { cannotTypeBecause?: string | undefined }): boolean {
  return secret.cannotTypeBecause === 'no_seal_key';
}

/**
The words for what is still missing, once, in the server's labels: the
required settings with nothing in them and the keys that are not set.
*/
export function missingWords(integration: {
  fields: readonly { isRequired: boolean; value: string; label: string }[];
  secrets: readonly { isSet: boolean; label: string }[];
}): string {
  const missing = [
    ...integration.fields
      .filter((field) => field.isRequired && field.value === '')
      .map((field) => field.label),
    ...integration.secrets.filter((secret) => !secret.isSet).map((secret) => secret.label),
  ];
  if (missing.length === 0) return '';
  const last = missing.at(-1) ?? '';
  const list = missing.length === 1 ? last : `${missing.slice(0, -1).join(', ')} and ${last}`;
  return `Needs ${list}.`;
}

/**
The setting that keeps the picked album's id. The pick step on the card owns
it: it is never drawn in the Set up dialog, and a pick is never saved with an
address or a key.
*/
export const ALBUM = 'album';
