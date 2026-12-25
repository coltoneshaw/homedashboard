import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { FaceRow } from './FaceRow';

describe('FaceRow', () => {
  it.each([
    { name: 'no one', people: samplePeople.slice(0, 0) },
    { name: 'one person', people: samplePeople.slice(0, 1) },
    { name: 'everyone', people: samplePeople },
  ])('draws a face for $name', ({ people }) => {
    renderUi(<FaceRow people={people} />);
    for (const person of people) expect(screen.getByText(person.name.charAt(0))).toBeVisible();
    for (const person of samplePeople.slice(people.length)) {
      expect(screen.queryByText(person.name.charAt(0))).not.toBeInTheDocument();
    }
  });
});
