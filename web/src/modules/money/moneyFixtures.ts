/**
Sample content for the parts of the Money screen the budget app has nothing
to say about: what the family asked to buy, and the monthly sit-down. The
budget itself is the server's (`useBudget`). Nothing here is an amount of
money, and nothing ever will be.
*/

/**
Something somebody asked to buy, in words.
*/
export interface Approval {
  id: string;
  what: string;
  /**
  Who asked, a person id.
  */
  askerId: number;
  /**
  When they asked, or why.
  */
  detail: string;
}

export const sampleApprovals: readonly Approval[] = [
  { id: 'a-cleats', what: 'New soccer cleats for Philip', askerId: 3, detail: 'Asked on Saturday' },
  { id: 'a-lego', what: 'A Lego set with star money', askerId: 4, detail: 'Asked yesterday' },
  { id: 'a-tires', what: 'Winter tires for the van', askerId: 1, detail: 'Before the first snow' },
  { id: 'a-class', what: 'Spring swim lessons', askerId: 2, detail: 'Sign up closes Friday' },
];

/**
An approval that has an answer.
*/
export interface Decision extends Approval {
  answer: 'yes' | 'not-now';
}

export const sampleDecided: readonly Decision[] = [
  {
    id: 'a-tree',
    what: 'A real Christmas tree',
    askerId: 2,
    detail: 'Last week',
    answer: 'yes',
  },
  {
    id: 'a-tablet',
    what: 'A second tablet',
    askerId: 3,
    detail: 'Last week',
    answer: 'not-now',
  },
];

export const sampleCheckIn = {
  when: 'Sunday, January 3',
  detail: 'After the boys are in bed. Look back at December, set January.',
} as const;
