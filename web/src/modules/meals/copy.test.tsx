import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { CopyMealPlanWeek, MealPlanCopy } from '@/lib/wire';
import { planStub, recipeDay } from '@/test/mealsPlan';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { mealPlanCopy, mealPlanDay, session } from '@/test/wireFixtures';
import { mealsModule } from './module';

// The screen's today is Monday 14 December, so next week starts on the 21st.
const NEXT = ['21', '22', '23', '24', '25', '26', '27'].map((day) => `2026-12-${day}`);

/*
Next week as the server answers: `planned` days are on the plan, `copied` ones
were just filled.
*/
function copied(planned: number, copiedCount: number): MealPlanCopy {
  return mealPlanCopy({
    days: NEXT.map((date, index) => mealPlanDay({ date, planned: index < planned })),
    copiedDays: NEXT.slice(0, copiedCount),
  });
}

function show(
  who: 'parent' | 'kid' | 'wall',
  answer: NonNullable<Stubs['POST /meals/plan/copy']>,
  extra: Stubs = {},
) {
  const sent: CopyMealPlanWeek[] = [];
  renderModule(mealsModule, {
    at: '/meals',
    who,
    api: {
      'GET /meals/plan': planStub({ 0: recipeDay() }),
      ...extra,
      'POST /meals/plan/copy': (request) => {
        sent.push(request.body);
        return answer(request);
      },
    },
  });
  return sent;
}

const button = () => screen.queryByRole('button', { name: 'Copy to next week' });

describe('Copy to next week', () => {
  it.each([
    {
      name: 'some were kept',
      result: copied(7, 4),
      lines: ['Copied 4 dinners', '3 days were already planned'],
    },
    { name: 'one copied, none kept', result: copied(1, 1), lines: ['Copied 1 dinner'] },
    {
      name: 'one kept',
      result: copied(7, 6),
      lines: ['Copied 6 dinners', '1 day was already planned'],
    },
    {
      name: 'all planned already',
      result: copied(7, 0),
      lines: ['Nothing was copied', '7 days were already planned'],
    },
  ])('for a parent says what happened when $name', async ({ result, lines }) => {
    const sent = show('parent', () => result);
    await userEvent.click(await screen.findByRole('button', { name: 'Copy to next week' }));
    const dialog = await screen.findByRole('dialog', { name: 'Next week' });
    for (const line of lines) expect(within(dialog).getByText(line)).toBeVisible();
    if (lines.length === 1) expect(within(dialog).queryByText(/already planned/)).toBeNull();
    expect(sent).toEqual([{ fromMonday: '2026-12-14', toMonday: '2026-12-21' }]);
    await userEvent.click(within(dialog).getByText('Close'));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Next week' })).toBeNull();
    });
  });

  it('shows the server’s sentence when this week has no dinners', async () => {
    show('parent', () => refuse(422, 'That week has no dinners to copy.'));
    await userEvent.click(await screen.findByRole('button', { name: 'Copy to next week' }));
    const dialog = await screen.findByRole('dialog', { name: 'Not changed' });
    expect(within(dialog).getByText('That week has no dinners to copy.')).toBeVisible();
  });

  it('is not drawn for a kid', async () => {
    show('kid', () => copied(7, 4));
    expect(await screen.findByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(button()).toBeNull();
  });

  it.each([
    {
      name: 'a bare wall asks for a parent’s PIN (parent_needed)',
      who: 'wall' as const,
      answer: () => refuse(403, 'This needs a parent.', { type: 'parent_needed' }),
      extra: {},
      pad: "A parent's PIN",
    },
    {
      name: 'a locked screen asks for a parent’s PIN (423)',
      who: 'parent' as const,
      answer: () => refuse(423, 'This screen is locked. It needs a parent’s PIN.'),
      extra: {
        'GET /session': () =>
          session({ isLocked: true, kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
      },
      pad: /parent's PIN/i,
    },
  ])(
    '$name, and closing the pad changes nothing and says nothing',
    async ({ who, answer, extra, pad }) => {
      const sent = show(who, answer, extra);
      await userEvent.click(await screen.findByRole('button', { name: 'Copy to next week' }));
      const dialog = await screen.findByRole('dialog', { name: pad });
      // The pad's cross: Mantine draws it with no name of its own.
      const cross = dialog.querySelector<HTMLButtonElement>('.mantine-Modal-close');
      if (!cross) throw new Error('the pad has no cross');
      await userEvent.click(cross);
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: pad })).toBeNull();
      });
      expect(screen.queryByRole('dialog', { name: 'Not changed' })).toBeNull();
      expect(screen.queryByRole('dialog', { name: 'Next week' })).toBeNull();
      expect(sent).toHaveLength(1);
      expect(button()).toBeVisible();
    },
  );
});
