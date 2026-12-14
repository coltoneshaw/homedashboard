import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { goalStatus } from '@/test/wireFixtures';
import { StatusPill } from './StatusPill';

describe('StatusPill', () => {
  it.each([
    ['ok', 'On track'],
    ['push', 'Needs a push'],
    ['over', 'Over this month'],
  ] as const)("shows the server's words for a goal that is %s", (tone, label) => {
    renderUi(<StatusPill status={goalStatus({ tone, label })} />);
    expect(screen.getByText(label)).toBeInTheDocument();
  });
});
