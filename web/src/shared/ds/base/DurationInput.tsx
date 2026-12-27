import { TextInput } from '@mantine/core';
import { useState } from 'react';
import type { DurationField } from './formFields';
import { clockOfSeconds } from './formRules';

/**
What the draft holds for what is typed in a duration: whole seconds for "9:01" or plain digits,
nothing for nothing, and what was typed for anything else so it can be called wrong.
*/
function secondsHeldOf(text: string): string {
  const typed = text.trim();
  const [, first, second, third] = /^(\d+):([0-5]\d)(?::([0-5]\d))?$/.exec(typed) ?? [];
  if (first === undefined || second === undefined) return typed;
  // "1:02:05" is hours, minutes and seconds; "9:01" is minutes and seconds.
  const [hours, minutes, seconds] =
    third === undefined
      ? [0, Number(first), Number(second)]
      : [Number(first), Number(second), Number(third)];
  return String(hours * 3600 + minutes * 60 + seconds);
}

/**
What a duration shows for what the draft holds: minutes and seconds, or what is held when it is not seconds.
*/
function durationShownOf(held: string): string {
  return /^\d+$/.test(held) ? clockOfSeconds(Number(held)) : held;
}

interface DurationInputProperties {
  field: Omit<DurationField<unknown>, 'key' | 'isShown'>;
  words: string;
  error: string | undefined;
  write: (next: string) => void;
  ariaLabel?: string;
}

/**
A length of time typed as "9:01"; what is typed stays as typed until the draft changes from outside.
*/
export function DurationInput({ field, words, error, write, ariaLabel }: DurationInputProperties) {
  const [typed, setTyped] = useState(() => durationShownOf(words));
  const shown = secondsHeldOf(typed) === words ? typed : durationShownOf(words);
  return (
    <TextInput
      {...(ariaLabel === undefined
        ? { label: field.label, description: field.description }
        : { 'aria-label': ariaLabel })}
      required={field.isRequired === true}
      inputMode="numeric"
      placeholder="m:ss"
      value={shown}
      error={error}
      onChange={(event) => {
        setTyped(event.currentTarget.value);
        write(secondsHeldOf(event.currentTarget.value));
      }}
      // A valid time is drawn as the clock when the box is left, so 45 reads 0:45 and 90 reads 1:30.
      onBlur={() => {
        setTyped(durationShownOf(secondsHeldOf(shown)));
      }}
    />
  );
}
