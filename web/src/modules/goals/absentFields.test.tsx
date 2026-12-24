import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalChange } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { eachSeries } from '@/test/goalSeries';
import { renderUi, stubApi } from '@/test/renderUi';
import { goal, goalDetail, personList } from '@/test/wireFixtures';
import { GoalSheetView } from './GoalSheetView';

const user = userEvent.setup({ delay: null });

// What the server leaves out of a goal, one thing at a time: nothing may be drawn as "undefined",
// and the form may not send what it was never given.
const left: { name: string; out: string[] }[] = [
  { name: 'a pillar the reader may not see', out: ['containerId'] },
  { name: 'what it continues', out: ['continuesGoalId', 'continuesKind'] },
  { name: 'what continues it', out: ['continuedByGoalId'] },
  { name: 'a due day', out: ['dueOn'] },
  { name: 'a source', out: ['source'] },
];

function sheetOf(out: readonly string[]) {
  const changed: GoalChange[] = [];
  const base = { ...goal({ id: 1, seriesId: 1 }) };
  for (const key of out) Reflect.deleteProperty(base, key);
  const detail = goalDetail({
    ...base,
    ...(out.includes('containerId') && { containerPath: [] }),
    can: { ...goal().can, canManage: true },
  });
  stubApi({
    ...goalsStubs(),
    'GET /people': () => personList(),
    ...eachSeries(() => detail),
    'PATCH /goals/{id}': ({ body }: { body: GoalChange }) => {
      changed.push(body);
      return detail;
    },
  });
  renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
  return changed;
}

describe('a goal with something left out', () => {
  it.each(left)('draws the sheet without $name, and never says "undefined"', async ({ out }) => {
    sheetOf(out);
    expect(await screen.findByText('About this goal')).toBeVisible();
    expect(document.body.textContent).not.toContain('undefined');
  });

  it.each(left)(
    'edits it without $name, and sends only the title that changed',
    async ({ out }) => {
      const changed = sheetOf(out);
      await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
      const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
      expect(dialog.textContent).not.toContain('undefined');
      const title = within(dialog).getByRole('textbox', { name: /Goal/ });
      await user.clear(title);
      await user.type(title, 'Read more books');
      await user.click(within(dialog).getByRole('button', { name: 'Save' }));
      await waitFor(() => {
        expect(changed).toEqual([{ title: 'Read more books' }]);
      });
    },
  );
});
