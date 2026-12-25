import { describe, expect, it } from 'vitest';
import { ApiError } from '@/lib/api';
import { outcomeOfRefusal } from './speech';

describe('how the speech route refuses', () => {
  it.each([
    {
      what: 'busy with a Retry-After',
      error: new ApiError(429, 'Slow down.', { retryAfterSeconds: 30, problemType: 'speech_busy' }),
      says: { outcome: 'busy', waitSeconds: 30, words: 'Slow down.' },
    },
    {
      what: 'busy with no Retry-After (or one that is not seconds)',
      error: new ApiError(429, 'Slow down.', { problemType: 'speech_busy' }),
      says: { outcome: 'busy', words: 'Slow down.' },
    },
    {
      what: 'quiet hours',
      error: new ApiError(409, 'Quiet.', { problemType: 'speech_quiet' }),
      says: { outcome: 'refused', words: 'Quiet.' },
    },
    {
      what: 'the voice being down',
      error: new ApiError(503, 'Down.', { problemType: 'speech_down' }),
      says: { outcome: 'refused', words: 'Down.' },
    },
    {
      what: 'off or not set up',
      error: new ApiError(404, 'No.'),
      says: { outcome: 'refused', words: 'No.' },
    },
    {
      what: 'too long or empty',
      error: new ApiError(422, 'No.'),
      says: { outcome: 'refused', words: 'No.' },
    },
    {
      what: 'a busy that is not the speech one',
      error: new ApiError(429, 'Slow down.', {
        retryAfterSeconds: 10,
        problemType: 'rate_limited',
      }),
      says: { outcome: 'refused', words: 'Slow down.' },
    },
    {
      what: 'something that is not an ApiError',
      error: new Error('boom'),
      says: { outcome: 'refused' },
    },
  ])('ends a press as $says.outcome for $what', ({ error, says }) => {
    expect(outcomeOfRefusal(error)).toEqual(says);
  });
});
