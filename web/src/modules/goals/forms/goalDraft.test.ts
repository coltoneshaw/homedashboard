import { describe, expect, it } from 'vitest';
import { goal, goalDetail } from '@/test/wireFixtures';
import { changeOf, draftOf } from './goalDraft';

describe('a goal whose pillar the reader may not see', () => {
  const unseen = goalDetail({ ...goal(), containerPath: [] });
  Reflect.deleteProperty(unseen, 'containerId');

  it('holds no pillar in the form, and not the word "undefined"', () => {
    expect(draftOf(unseen).container).toBe('');
  });

  it('changes nothing about the pillar when nothing else changed', () => {
    expect(changeOf(draftOf(unseen), unseen)).toEqual({});
  });

  it('moves it when a pillar is picked', () => {
    expect(changeOf({ ...draftOf(unseen), container: '5' }, unseen)).toEqual({ containerId: 5 });
  });
});
