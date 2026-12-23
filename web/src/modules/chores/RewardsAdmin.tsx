import { useRef } from 'react';
import { IconArrowDown, IconArrowUp } from '@tabler/icons-react';
import { CrudAdmin } from '@/shared/admin';
import { Badge, Callout, IconButton } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { Reward, RewardInput } from '@/lib/wire';
import { useAddReward } from './api/useAddReward';
import { useChangeReward } from './api/useChangeReward';
import { useOrderRewards } from './api/useOrderRewards';
import { useRemoveReward } from './api/useRemoveReward';
import { useRewardShop } from './api/useRewardShop';

interface RewardRow {
  id: string;
  title: string;
  detail: string;
  /**
  Stars, exactly as the server sent them.
  */
  cost: number;
  isOnWheel: boolean;
}

const blank: RewardRow = { id: '', title: '', detail: '', cost: 5, isOnWheel: false };

function rowOf(reward: Reward): RewardRow {
  return {
    id: String(reward.id),
    title: reward.title,
    detail: reward.detail ?? '',
    cost: reward.cost,
    isOnWheel: reward.isOnWheel,
  };
}

function inputOf(row: RewardRow): RewardInput {
  const detail = row.detail.trim();
  return {
    title: row.title.trim(),
    ...(detail !== '' && { detail }),
    cost: row.cost,
    isOnWheel: row.isOnWheel,
  };
}

/**
Admin, Rewards: what stars buy, what each costs, and what is on the spin wheel, as the server keeps them.
*/
export function RewardsAdmin() {
  const shop = useRewardShop();
  const add = useAddReward();
  const change = useChangeReward();
  const remove = useRemoveReward();
  const order = useOrderRewards();
  const isBusy = add.isPending || change.isPending || remove.isPending || order.isPending;
  const refusal = add.error ?? change.error ?? remove.error ?? order.error;

  // Set at once, not on the next draw, so a second press in the same breath sends nothing.
  const inFlight = useRef(false);
  const send = (go: (settled: { onSettled: () => void }) => void) => {
    if (inFlight.current) return;
    inFlight.current = true;
    add.reset();
    change.reset();
    remove.reset();
    order.reset();
    go({
      onSettled: () => {
        inFlight.current = false;
      },
    });
  };

  return (
    <QueryState query={shop} errorTitle="Could not load the rewards">
      {({ rewards }) => {
        const rows = rewards.map((reward) => rowOf(reward));
        const move = (id: string, by: -1 | 1) => {
          const ids = rows.map((row) => Number(row.id));
          const from = ids.indexOf(Number(id));
          const to = from + by;
          const moved = ids[from];
          const other = ids[to];
          if (moved === undefined || other === undefined) return;
          ids[from] = other;
          ids[to] = moved;
          send((settled) => {
            order.mutate(ids, settled);
          });
        };
        return (
          <CrudAdmin
            title="Rewards"
            about="What the family can spend stars on. Prizes on the wheel can come up on a spin."
            addLabel="Add a reward"
            rows={rows}
            isStacking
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
                    <Badge tone="plain">Not on the wheel</Badge>
                  ),
              },
            ]}
            fields={[
              { kind: 'text', key: 'title', label: 'Reward', isRequired: true },
              { kind: 'text', key: 'detail', label: 'What it is' },
              { kind: 'number', key: 'cost', label: 'Stars it costs', min: 1, max: 500 },
              {
                kind: 'switch',
                key: 'isOnWheel',
                label: 'In the spin wheel',
                description: 'It can come up as a prize on a spin.',
              },
            ]}
            rowActions={(row) => (
              <>
                <IconButton
                  kind="soft"
                  label={`Move ${row.title} up`}
                  icon={IconArrowUp}
                  disabled={isBusy || row.id === rows[0]?.id}
                  onClick={() => {
                    move(row.id, -1);
                  }}
                />
                <IconButton
                  kind="soft"
                  label={`Move ${row.title} down`}
                  icon={IconArrowDown}
                  disabled={isBusy || row.id === rows.at(-1)?.id}
                  onClick={() => {
                    move(row.id, 1);
                  }}
                />
              </>
            )}
            onAdd={(row) => {
              send((settled) => {
                add.mutate(inputOf(row), settled);
              });
            }}
            onSave={(row) => {
              send((settled) => {
                change.mutate({ id: Number(row.id), input: inputOf(row) }, settled);
              });
            }}
            onRemove={(id) => {
              send((settled) => {
                remove.mutate(Number(id), settled);
              });
            }}
          >
            {refusal ? (
              <Callout kind="error" title="That did not save">
                {refusal.message}
              </Callout>
            ) : null}
          </CrudAdmin>
        );
      }}
    </QueryState>
  );
}
