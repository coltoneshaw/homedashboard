import { describe, expect, it } from 'vitest';
import { cssVariables, personStyle } from './cssVariables';

describe('cssVariables', () => {
  it('keeps the variables that have a value', () => {
    expect(cssVariables({ '--person': '#9be7b8', '--columns': 10, '--circle': undefined })).toEqual(
      {
        '--person': '#9be7b8',
        '--columns': 10,
      },
    );
  });
});

describe('personStyle', () => {
  it("sets --person to the person's colour", () => {
    expect(personStyle('#9be7b8')).toEqual({ '--person': '#9be7b8' });
  });

  it('is nothing without a colour', () => {
    expect(personStyle(undefined)).toBeUndefined();
  });
});
