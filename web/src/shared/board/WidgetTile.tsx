import { ActionIcon, Popover } from '@mantine/core';
import { IconAdjustmentsHorizontal } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { pick, Tile } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import { useFrame } from './frame';

/**
How much a tile matters on its board. lead is the one loud tile; quiet is supporting detail.
*/
type Emphasis = 'lead' | 'normal' | 'quiet';

/**
Whose the tile is: the whole family, or one person by their colour.
*/
type Owner = 'family' | { color: string };

interface WidgetTileProperties {
  /**
  The small capital label at the top.
  */
  label: string;
  /**
  What the tile is called in its controls ("Move Read 20 books earlier"). Left out, the label.
  */
  title?: string;
  hint?: string;
  /**
  Who it belongs to. The theme turns this into a colour; a widget never names one.
  */
  owner?: Owner;
  emphasis?: Emphasis;
  /**
  How many things need attention that the tile does not already show.
  */
  count?: number;
  countLabel?: string;
  /**
  Opens the full-screen version.
  */
  onOpen?: () => void;
  /**
  Small controls at the end of the label row. Hidden while arranging.
  */
  actions?: ReactNode;
  /**
  What the settings button opens. With it, the tile has the button.
  */
  settings?: ReactNode;
  children: ReactNode;
}

function tone(owner: Owner | undefined, emphasis: Emphasis) {
  if (emphasis === 'lead') return { tone: 'dark', isRaised: true } as const;
  if (owner === 'family') return { tone: 'sun' } as const;
  if (owner) return { color: owner.color } as const;
  return { tone: emphasis === 'quiet' ? 'quiet' : 'plain' } as const;
}

/**
The container a widget draws itself in. A widget says what the tile is,
whose it is and how much it matters; this decides how that looks, and adds
the settings button. The board gives the tile its shape and, while it is
being arranged, its move and resize controls. Outside a board it is a plain tile.
*/
export function WidgetTile({
  label,
  title = label,
  hint,
  owner,
  emphasis = 'normal',
  count,
  countLabel,
  onOpen,
  actions,
  settings,
  children,
}: WidgetTileProperties) {
  const isArranging = useFrame()?.isArranging === true;
  return (
    <Tile
      label={label}
      name={title}
      {...tone(owner, emphasis)}
      {...(hint ? { hint } : {})}
      {...(count === undefined ? {} : { count })}
      {...(countLabel === undefined ? {} : { countLabel })}
      {...(onOpen ? { onOpen } : {})}
      actions={
        <>
          {isArranging ? null : actions}
          {settings ? (
            <Popover position="bottom-end" withArrow>
              <Popover.Target>
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  c="var(--mantine-color-text)"
                  className={pick(classes, 'above')}
                  my="calc(var(--mantine-spacing-sm) * -1)"
                  aria-label={`Settings for ${title}`}
                >
                  <IconAdjustmentsHorizontal aria-hidden />
                </ActionIcon>
              </Popover.Target>
              <Popover.Dropdown>{settings}</Popover.Dropdown>
            </Popover>
          ) : null}
        </>
      }
    >
      {children}
    </Tile>
  );
}
