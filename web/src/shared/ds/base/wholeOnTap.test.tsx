import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Text } from './Text';
import { Title } from './Title';

// A clamp whose whole words are one press away says so; nothing else does.
describe('isWholeOnTap', () => {
  it.each([
    {
      name: 'a Title marked',
      node: (
        <Title order={4} lineClamp={2} isWholeOnTap>
          Captain Biscuit
        </Title>
      ),
      isMarked: true,
    },
    {
      name: 'a Text marked',
      node: (
        <Text lineClamp={2} isWholeOnTap>
          Captain Biscuit
        </Text>
      ),
      isMarked: true,
    },
    {
      name: 'a Title not marked',
      node: (
        <Title order={4} lineClamp={2}>
          Captain Biscuit
        </Title>
      ),
      isMarked: false,
    },
    {
      name: 'a Title marked with no clamp',
      node: (
        <Title order={4} isWholeOnTap>
          Captain Biscuit
        </Title>
      ),
      isMarked: false,
    },
    {
      name: 'a Text marked with no clamp',
      node: <Text isWholeOnTap>Captain Biscuit</Text>,
      isMarked: false,
    },
    { name: 'a Text not marked', node: <Text>Captain Biscuit</Text>, isMarked: false },
  ])('$name: $isMarked', ({ node, isMarked }) => {
    renderUi(node);
    const words = screen.getByText('Captain Biscuit');
    expect(words.dataset['wholeOnTap'] !== undefined).toBe(isMarked);
  });
});
