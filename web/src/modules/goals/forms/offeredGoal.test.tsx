import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalChoice, GoalNew, GoalSourceCheck, GoalSourcePick } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { goalDetail, goalType, goalTypeField, goalTypeList, goalUnit } from '@/test/wireFixtures';
import { goalsModule } from '../module';

const user = userEvent.setup({ delay: null });

const handType = goalType({ unit: goalUnit({ label: 'books' }) });
const offer = goalType({
  key: 'tracker.saving',
  label: 'Saved this month',
  module: 'tracker',
  hand: 'none',
  fields: [
    goalTypeField({ key: 'account', label: 'Account', help: 'Which account.' }),
    goalTypeField({ key: 'tags', label: 'Tags', kind: 'many', isRequired: false }),
    goalTypeField({ key: 'only', label: 'Only mine', kind: 'switch', isRequired: false }),
  ],
});

const accounts: GoalChoice[] = [
  { value: 'a1', label: 'Everyday', group: '' },
  { value: 'a2', label: 'Holiday', group: '' },
];

interface Server {
  // An answer a stub gives more than once is made each time: a refusal's body can be read once.
  checks?: GoalSourceCheck | (() => Response);
  make?: () => Response;
  accounts?: GoalChoice[] | 'pending' | 'failing';
  types?: ReturnType<typeof goalType>[];
}

function show({ checks, make, accounts: list = accounts, types = [offer, handType] }: Server = {}) {
  const asked: { key: string | undefined; body: GoalSourcePick }[] = [];
  const made: GoalNew[] = [];
  renderModule(goalsModule, {
    at: '/goals',
    api: {
      ...goalsStubs(),
      'GET /goal-types': () => goalTypeList({ types }),
      'GET /goal-types/{key}/fields/{field}/choices': ({
        path,
      }: {
        path: Record<string, string>;
      }) => {
        if (path['field'] !== 'account') {
          return { choices: [{ value: 't1', label: 'Fun', group: 'Kinds' }] };
        }
        // A list that never answers is still on its way; one that fails is refused.
        if (list === 'pending') return new Promise<never>(() => undefined);
        return list === 'failing' ? refuse(500, 'The list could not be read.') : { choices: list };
      },
      'POST /goal-types/{key}/check': ({
        path,
        body,
      }: {
        path: Record<string, string>;
        body: GoalSourcePick;
      }) => {
        asked.push({ key: path['key'], body });
        const ok: GoalSourceCheck = { state: 'ok', detail: '', openLabel: '', openUrl: '' };
        return typeof checks === 'function' ? checks() : (checks ?? ok);
      },
      'POST /goals': ({ body }: { body: GoalNew }) => {
        if (make) return make();
        made.push(body);
        return goalDetail();
      },
    },
  });
  return { asked, made };
}

async function openDialog() {
  await user.click(await screen.findByRole('button', { name: 'Add goal' }));
  return screen.findByRole('dialog', { name: 'Add goal' });
}

async function fillOffer(dialog: HTMLElement) {
  await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Save for a trip');
  await user.selectOptions(within(dialog).getByLabelText('Kind'), 'Saved this month');
  await user.selectOptions(await within(dialog).findByLabelText(/Account/), 'Holiday');
  await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '500');
}

describe('Add goal for a type a module offers', () => {
  it('lists the hand-logged types first and starts on one', async () => {
    show();
    const dialog = await openDialog();
    const kind = within(dialog).getByLabelText('Kind');
    await waitFor(() => {
      expect(
        within(kind)
          .getAllByRole('option')
          .map((option) => option.textContent),
      ).toEqual(['Count', 'Saved this month']);
    });
    expect(kind).toHaveValue('count');
    expect(within(dialog).queryByLabelText(/Account/)).toBeNull();
  });

  it("shows the offer's own fields once it is chosen, and takes them away again", async () => {
    show();
    const dialog = await openDialog();
    await user.selectOptions(await within(dialog).findByLabelText('Kind'), 'Saved this month');
    expect(await within(dialog).findByLabelText(/Account/)).toBeVisible();
    expect(within(dialog).getByText('Which account.')).toBeVisible();
    expect(within(dialog).getByText('Kinds')).toBeVisible();
    expect(within(dialog).getByRole('switch', { name: 'Only mine' })).toBeVisible();
    await user.selectOptions(within(dialog).getByLabelText('Kind'), 'Count');
    expect(within(dialog).queryByLabelText(/Account/)).toBeNull();
  });

  it('says so, and how to fix it, when a list has nothing to pick', async () => {
    show({ accounts: [] });
    const dialog = await openDialog();
    await user.selectOptions(await within(dialog).findByLabelText('Kind'), 'Saved this month');
    expect(await within(dialog).findByText('Which account. Nothing to pick yet.')).toBeVisible();
    expect(within(dialog).getByLabelText(/Account/)).toBeDisabled();
  });

  it.each([
    { name: 'on its way', accounts: 'pending' as const, said: 'Loading' },
    { name: 'refused', accounts: 'failing' as const, said: 'Could not load' },
  ])('says a list is $name, and never that it is empty', async ({ accounts: given, said }) => {
    show({ accounts: given });
    const dialog = await openDialog();
    await user.selectOptions(await within(dialog).findByLabelText('Kind'), 'Saved this month');
    expect(await within(dialog).findByText(said)).toBeVisible();
    expect(within(dialog).queryByText(/Nothing to pick yet/)).toBeNull();
    expect(within(dialog).queryByLabelText(/Account/)).toBeNull();
  });

  it('makes the goal with what was picked, and asks the module only for a suggestion', async () => {
    const at = show();
    const dialog = await openDialog();
    await fillOffer(dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(at.made).toHaveLength(1);
    });
    // The module is asked about the pick while the form is filled in, never as a step of Save, and
    // always the same pick.
    const same = { key: 'tracker.saving', body: { picked: { account: ['a2'], only: ['false'] } } };
    expect(at.asked.length).toBeGreaterThanOrEqual(1);
    expect(at.asked.every((each) => JSON.stringify(each) === JSON.stringify(same))).toBe(true);
    expect(at.made[0]?.picked).toEqual({ account: ['a2'], only: ['false'] });
    expect(at.made[0]?.typeKey).toBe('tracker.saving');
  });

  it.each([
    {
      name: 'a pick the module cannot read',
      make: () => refuse(400, 'That account is gone.'),
      said: 'That account is gone.',
    },
    {
      name: 'a goal the server will not make yet',
      make: () => refuse(409, 'That goal is not ready yet.'),
      said: 'That goal is not ready yet.',
    },
    {
      name: 'a goal only the module keeps',
      make: () => refuse(409, 'This goal counts what another screen keeps.'),
      said: 'This goal counts what another screen keeps.',
    },
  ])("shows the server's sentence for $name and keeps the form", async ({ said, ...server }) => {
    const at = show(server);
    const dialog = await openDialog();
    await fillOffer(dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText(said)).toBeVisible();
    expect(at.made).toHaveLength(0);
    expect(within(dialog).getByRole('textbox', { name: /Goal/ })).toHaveValue('Save for a trip');
  });

  it.each([
    { name: 'a target the module suggests', suggested: 500_000, shown: 'Use 500', typed: '' },
    { name: 'none the module suggests', suggested: undefined, shown: undefined, typed: '' },
    {
      name: 'a suggestion where the parent has typed a target',
      suggested: 500_000,
      shown: undefined,
      typed: '40',
    },
  ])('offers $name beside the pick', async ({ suggested, shown, typed }) => {
    show({
      checks: {
        state: 'ok',
        detail: '',
        openLabel: '',
        openUrl: '',
        ...(suggested !== undefined && { suggestedTargetMilli: suggested }),
      },
    });
    const dialog = await openDialog();
    await user.selectOptions(await within(dialog).findByLabelText('Kind'), 'Saved this month');
    if (typed !== '')
      await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), typed);
    await user.selectOptions(await within(dialog).findByLabelText(/Account/), 'Holiday');
    await waitFor(() => {
      expect(within(dialog).queryByRole('button', { name: /^Use / })?.textContent).toBe(shown);
    });
    if (shown === undefined) return;
    await user.click(within(dialog).getByRole('button', { name: shown }));
    expect(within(dialog).getByRole('textbox', { name: /Target/ })).toHaveValue('500');
    expect(within(dialog).queryByRole('button', { name: /^Use / })).toBeNull();
  });

  it('asks nothing until every required field is picked, and shows no error if the module will not say', async () => {
    const at = show({ checks: () => refuse(403, 'Only a parent can do that.') });
    const dialog = await openDialog();
    await user.selectOptions(await within(dialog).findByLabelText('Kind'), 'Saved this month');
    await within(dialog).findByLabelText(/Account/);
    expect(at.asked).toEqual([]);
    await user.selectOptions(within(dialog).getByLabelText(/Account/), 'Holiday');
    await waitFor(() => {
      expect(at.asked).toHaveLength(1);
    });
    expect(within(dialog).queryByText('Only a parent can do that.')).toBeNull();
  });

  it('asks nothing of the module for a goal logged by hand', async () => {
    const at = show();
    const dialog = await openDialog();
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Read');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '12');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(at.made).toHaveLength(1);
    });
    expect(at.asked).toEqual([]);
    expect(at.made[0]).not.toHaveProperty('picked');
  });
});
