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
} as const;

/**
Why connecting cannot work yet, and what to set first.
*/
export const cannotConnectWords = {
  noSealKey: 'Set INTEGRATIONS_SEAL_KEY on the server, then restart it.',
  noPublicUrl: 'Set PUBLIC_URL on the server to the address this site opens at.',
  publicUrlNotHttps: 'This service takes only https. Set PUBLIC_URL to an https address.',
  missingClient: 'Type the client id and client secret under Keys.',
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
export function toDoAfter(kind: 'wrongKey' | 'missingPermission' | 'unreachable', missing: string) {
  if (kind === 'wrongKey')
    return 'The key was refused. Type it again under Keys, or connect again.';
  if (kind === 'missingPermission') {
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
  state: 'connected' | 'notSetUp' | 'wrongKey' | 'missingPermission' | 'unreachable',
  missing = '',
) {
  const words = {
    connected: { tone: 'success', words: 'Answered.' },
    notSetUp: { tone: 'attention', words: 'Not set up yet. Set the address and keys first.' },
    wrongKey: { tone: 'error', words: toDoAfter('wrongKey', '') },
    missingPermission: { tone: 'error', words: toDoAfter('missingPermission', missing) },
    unreachable: { tone: 'error', words: toDoAfter('unreachable', '') },
  } as const;
  return words[state];
}
