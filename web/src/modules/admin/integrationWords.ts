/**
How an integration, or one parent's connection to it, stands: the words and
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
Why an attempt was made.
*/
export const causeWords = {
  timer: 'On its timer',
  manual: 'Asked for',
  check: 'A check',
} as const;
