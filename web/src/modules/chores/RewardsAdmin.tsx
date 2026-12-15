import { Badge } from '@mantine/core';
import { CrudAdmin, rowActions } from '@/shared/admin';
import { useRewardRows } from './choresAdminStore';
import type { RewardRow } from './choresAdminStore';

const blank: RewardRow = { id: '', title: '', detail: '', cost: 5, isOnWheel: false };

/**
Admin, Rewards: what stars buy, what each costs, and what is on the spin wheel.
*/
export function RewardsAdmin() {
  const [rewards, setRewards] = useRewardRows();
  return (
    <CrudAdmin
      title="Rewards"
      about="What the family can spend stars on. Prizes on the wheel can come up on a spin."
      addLabel="Add a reward"
      rows={rewards}
      blank={blank}
      nameOf={(reward) => reward.title}
      columns={[
        { header: 'Reward', cell: (reward) => reward.title },
        { header: 'What it is', cell: (reward) => reward.detail },
        { header: 'Stars', cell: (reward) => reward.cost },
        {
          header: 'Spin wheel',
          cell: (reward) =>
            reward.isOnWheel ? (
              <Badge>On the wheel</Badge>
            ) : (
              <Badge variant="default">Not on the wheel</Badge>
            ),
        },
      ]}
      fields={[
        { kind: 'text', key: 'title', label: 'Reward', isRequired: true },
        { kind: 'text', key: 'detail', label: 'What it is' },
        { kind: 'number', key: 'cost', label: 'Stars it costs', min: 1, max: 100 },
        {
          kind: 'switch',
          key: 'isOnWheel',
          label: 'In the spin wheel',
          description: 'It can come up as a prize on a spin.',
        },
      ]}
      {...rowActions(rewards, setRewards)}
    />
  );
}
