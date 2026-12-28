import { Group, Menu, Popover, Stack } from '@mantine/core';
import { IconAdjustmentsHorizontal, IconDots } from '@tabler/icons-react';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { ApiError } from '@/lib/api';
import { canPass } from '@/lib/serverAway';
import { Button, Icon, IconButton, Notice, pick, Text, Tile } from '@/shared/ds';
import type { IconPicture } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import { useFrame } from './frame';
import { ageWords } from './ageWords';
import { useAskParent } from './useAskParent';
import { useNow } from './useNow';
import { useSession } from './useSession';
import type { Followed } from './useFollowed';
import type { Metric } from './metric';

/**
How much a tile matters on its board. lead is the one loud tile; quiet is supporting detail.
*/
type Emphasis = 'lead' | 'alarm' | 'normal' | 'quiet';

/**
Whose the tile is: the whole family, or one person by their color.
*/
type Owner = 'family' | { color: string };

/**
Something the tile can do, as a button in its label row. The tile says what
it is and what it runs; the container draws it the same on every tile and
asks for a parent's PIN first when it is only for parents.
*/
export interface TileAction {
  label: string;
  icon?: IconPicture;
  onRun: () => void;
  /**
  Only a grown-up does this. On the wall it asks for a parent's PIN first.
  */
  isForParents?: boolean;
  /**
  The action is running: the button shows as loading and a tap does nothing.
  */
  isBusy?: boolean;
}

interface Frame {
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
  What the marks and shades on the tile mean, behind an info button in its label row.
  */
  info?: ReactNode;
  /**
  Who it belongs to. The theme turns this into a color; a widget never names one.
  */
  owner?: Owner;
  emphasis?: Emphasis;
  /**
  Draws a family tile light, with a small dot by its label, instead of the
  full family fill. Asked for by the widget: a tile that says nothing keeps
  the fill, and one that leads keeps its own look.
  */
  isLight?: boolean;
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
  A word on how it is going at the end of the label row, or a tile's own step
  through time there (a month and its arrows). Not the tile's actions.
  */
  status?: ReactNode;
  /**
  What the tile can do. One or two are buttons; more go in a menu. Hidden while arranging.
  */
  actions?: readonly TileAction[];
  /**
  What the settings button opens, for settings the widget keeps itself. A
  widget whose settings belong to the tile declares `Settings` on its
  definition instead, and the board shows them while arranging.
  */
  settings?: ReactNode;
  /**
  Set while the outside system the tile reads is not connected. The tile
  draws this notice instead of its content and does not draw the query. The
  widget has already called its own hooks, so one whose query would fail
  while not connected turns it off (`enabled: isConnected`) or makes none.
  The widget gives it only while it is true, so the tile goes live when the
  key arrives with no code change. It is not an error and not an empty list.
  */
  notConnected?: NotConnected;
  /**
  Puts the empty notice in the middle of the tile, for a tall tile with nothing in it.
  */
  isEmptyCentered?: boolean;
}

/**
What a not-connected tile says: what is missing, and what to do about it.
*/
export interface NotConnected {
  title: string;
  detail?: string;
  /**
  A button, such as "Connect it in Admin".
  */
  action?: ReactNode;
}

/**
What goes in the tile: content the widget already has, or a query the
container waits for. With a query the loading, failed and empty states are
drawn here, the same on every tile, and the widget only draws its data.
*/
type Content<Data> =
  | { query?: undefined; followed?: undefined; children: ReactNode }
  | {
      query?: undefined;
      followed?: undefined;
      notConnected: NotConnected;
      children?: ReactNode;
    }
  | {
      /**
      What `useFollowed` returned. Its standings are drawn here: loading,
      nothing yet, could not read and not available in place of the number,
      an old reading and a part gone as a quiet line under it. `unlinked`
      draws `ifUnlinked`, the tile as it is by hand.
      */
      followed: Followed;
      ifUnlinked: ReactNode;
      /**
      What a parent is told when the number is not available. Defaults to a
      plain sentence. Everyone else is told one sentence that is the same
      for every reason, so nothing gives away what is hidden.
      */
      goneTitle?: string;
      goneDetail?: string;
      query?: undefined;
      children: (metric: Metric) => ReactNode;
    }
  | {
      followed?: undefined;
      query: UseQueryResult<Data>;
      /**
      True when there is nothing to show. Left out, data is never empty.
      */
      isEmpty?: (data: Data) => boolean;
      /**
      What to say when there is nothing: "No dinner planned".
      */
      emptyTitle?: string;
      emptyDetail?: string;
      children: (data: Data) => ReactNode;
    };

type WidgetTileProperties<Data> = Frame & Content<Data>;

function tone(owner: Owner | undefined, emphasis: Emphasis, isLight: boolean) {
  if (emphasis === 'alarm') return { tone: 'night' } as const;
  if (emphasis === 'lead') return { tone: 'dark', isRaised: true } as const;
  if (owner === 'family' && isLight) return { tone: 'plain', hasFamilyDot: true } as const;
  if (owner === 'family') return { tone: 'sun' } as const;
  if (owner) return { color: owner.color } as const;
  return { tone: emphasis === 'quiet' ? 'quiet' : 'plain' } as const;
}

const LOCKED = 423;
const NOT_ALLOWED = 403;

/**
A read the wall refused until a parent unlocks it. Nothing private is drawn
and nothing looks broken. Where the wall can ask for a PIN, a button does;
anywhere else there is no button, because there is nobody to ask.
*/
function Locked({ retry }: { retry: () => void }) {
  const parent = useAskParent();
  return (
    <>
      <Notice
        kind="locked"
        title="Locked"
        detail="A parent can unlock this."
        // No button when a parent is already signed in or there is no session.
        {...(parent.isLocked
          ? {
              action: (
                <Button
                  kind="quiet"
                  onClick={() => {
                    parent.ask(retry);
                  }}
                >
                  Unlock
                </Button>
              ),
            }
          : {})}
      />
      {parent.gate}
    </>
  );
}

/**
An old reading's age, under the number it kept: "Last read 2 hours ago".
*/
function StaleLine({ asOf }: { asOf: number }) {
  const now = useNow();
  return (
    <Text size="sm" tone="quiet">
      {`Last read ${ageWords(Math.max(0, now.at - asOf))}`}
    </Text>
  );
}

/**
A followed number that is not sent. A parent is told why when the server
says, and how to pick again; anyone else gets one sentence for every reason.
*/
function Unavailable({
  title,
  detail,
  reason,
}: {
  title: string;
  detail: string;
  reason: 'off' | 'gone' | undefined;
}) {
  const session = useSession();
  const isParent = session.data?.authenticated === true && session.data.canAdmin;
  if (!isParent) return <Notice kind="not-shown" title="Not available here" />;
  if (reason === 'off') {
    return (
      <Notice
        kind="empty"
        title="Its module is off"
        detail="Turn it on in Admin, or link this tile again while arranging."
      />
    );
  }
  return <Notice kind="empty" title={title} detail={detail} />;
}

/**
What a tile shows for its content: the data, or why there is none yet.
*/
function TryAgain({ onClick }: { onClick: () => void }) {
  return (
    <Button kind="quiet" onClick={onClick}>
      Try again
    </Button>
  );
}

function body<Data>(
  content: Content<Data> | { query?: undefined; followed?: undefined; children?: ReactNode },
  isEmptyCentered = false,
): ReactNode {
  if (content.followed) {
    const {
      followed,
      ifUnlinked,
      goneTitle = 'This is no longer there',
      goneDetail = 'What this tile followed has gone. While arranging, link it again.',
      children,
    } = content;
    switch (followed.state) {
      case 'unlinked': {
        return ifUnlinked;
      }
      case 'loading': {
        return (
          <Notice
            kind="waiting"
            title="Loading"
            {...(followed.isFetching && { action: <TryAgain onClick={followed.retry} /> })}
          />
        );
      }
      case 'failed': {
        return (
          <Notice
            kind="error"
            title="This did not load"
            detail={followed.error.message}
            action={
              <Button kind="quiet" onClick={followed.retry}>
                Try again
              </Button>
            }
          />
        );
      }
      case 'unavailable': {
        return <Unavailable title={goneTitle} detail={goneDetail} reason={followed.reason} />;
      }
      case 'empty': {
        return <Notice kind="empty" title="Nothing yet" />;
      }
      case 'ready': {
        const { standing } = followed.metric;
        if (standing === undefined) return children(followed.metric);
        return (
          <Stack gap="xs" flex={1} mih={0}>
            {children(followed.metric)}
            {standing.is === 'stale' ? (
              <StaleLine asOf={standing.asOf} />
            ) : (
              <Text size="sm" tone="quiet">
                Part of this has gone
              </Text>
            )}
          </Stack>
        );
      }
    }
  }
  if (content.query === undefined) return content.children;
  const { query, isEmpty, emptyTitle = 'Nothing here yet', emptyDetail, children } = content;
  // The server cannot be reached: the tile keeps what it last showed, or waits
  // quietly, while the shell's band says it once and asks again.
  const isPassing = query.isError && canPass(query.error);
  if (isPassing && query.isRefetchError) return children(query.data);
  if (isPassing) return <Notice kind="waiting" title="Loading" />;
  if (query.isPending) {
    return (
      <Notice
        kind="waiting"
        title="Loading"
        {...(query.fetchStatus === 'fetching' && {
          action: (
            <TryAgain
              onClick={() => {
                void query.refetch();
              }}
            />
          ),
        })}
      />
    );
  }
  if (query.isError && query.error instanceof ApiError) {
    // Says nothing about what is hidden: no name, no detail from the server.
    if (query.error.status === NOT_ALLOWED)
      return <Notice kind="not-shown" title="Not shown here" />;
    if (query.error.status === LOCKED) {
      return (
        <Locked
          retry={() => {
            void query.refetch();
          }}
        />
      );
    }
  }
  if (query.isError) {
    return (
      <Notice
        kind="error"
        title="This did not load"
        detail={query.error.message}
        action={
          <Button
            kind="quiet"
            onClick={() => {
              void query.refetch();
            }}
          >
            Try again
          </Button>
        }
      />
    );
  }
  if (isEmpty?.(query.data)) {
    const notice = (
      <Notice kind="empty" title={emptyTitle} {...(emptyDetail ? { detail: emptyDetail } : {})} />
    );
    return isEmptyCentered ? (
      <Stack flex={1} justify="center">
        {notice}
      </Stack>
    ) : (
      notice
    );
  }
  return children(query.data);
}

/**
The tile's actions: up to two as buttons, more behind one menu.
*/
function Actions({ actions, title }: { actions: readonly TileAction[]; title: string }) {
  const parent = useAskParent();
  const run = (action: TileAction) => {
    if (action.isBusy) return;
    if (action.isForParents) parent.ask(action.onRun);
    else action.onRun();
  };
  return (
    <>
      {actions.length <= 2 ? (
        <Group gap="xs" wrap="nowrap" className={pick(classes, 'above')}>
          {actions.map((action) => (
            <Button
              key={action.label}
              size="compact-sm"
              kind="quiet"
              loading={action.isBusy === true}
              leftSection={action.icon ? <Icon of={action.icon} size="sm" /> : undefined}
              onClick={() => {
                run(action);
              }}
            >
              {action.label}
            </Button>
          ))}
        </Group>
      ) : (
        <Menu position="bottom-end" withArrow>
          <Menu.Target>
            <IconButton
              kind="ghost"
              className={pick(classes, 'above')}
              label={`More for ${title}`}
              icon={IconDots}
            />
          </Menu.Target>
          <Menu.Dropdown>
            {actions.map((action) => (
              <Menu.Item
                key={action.label}
                leftSection={action.icon ? <Icon of={action.icon} size="sm" /> : undefined}
                onClick={() => {
                  run(action);
                }}
              >
                {action.label}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
      )}
      {parent.gate}
    </>
  );
}

/**
The container a widget draws itself in. A widget says what the tile is,
whose it is, how much it matters, what it can do and where its data comes
from; this decides how all of that looks, the same on every tile. The board
gives the tile its shape and, while it is being arranged, its move, resize
and settings controls. Outside a board it is a plain tile.
*/
export function WidgetTile<Data = never>({
  label,
  title = label,
  hint,
  info,
  owner,
  emphasis = 'normal',
  isLight = false,
  count,
  countLabel,
  onOpen,
  status,
  actions = [],
  settings,
  notConnected,
  isEmptyCentered = false,
  ...content
}: WidgetTileProperties<Data>) {
  const isArranging = useFrame()?.isArranging === true;
  return (
    <Tile
      label={label}
      name={title}
      {...tone(owner, emphasis, isLight)}
      {...(hint ? { hint } : {})}
      {...(info ? { info } : {})}
      {...(count === undefined ? {} : { count })}
      {...(countLabel === undefined ? {} : { countLabel })}
      {...(onOpen ? { onOpen } : {})}
      actions={
        Boolean(status) || Boolean(settings) || (!isArranging && actions.length > 0) ? (
          <>
            {status}
            {isArranging || actions.length === 0 ? null : (
              <Actions actions={actions} title={title} />
            )}
            {settings ? (
              <Popover position="bottom-end" withArrow>
                <Popover.Target>
                  <IconButton
                    kind="ghost"
                    className={pick(classes, 'above')}
                    my="calc(var(--mantine-spacing-sm) * -1)"
                    label={`Settings for ${title}`}
                    icon={IconAdjustmentsHorizontal}
                  />
                </Popover.Target>
                <Popover.Dropdown>{settings}</Popover.Dropdown>
              </Popover>
            ) : null}
          </>
        ) : null
      }
    >
      {notConnected ? (
        <Notice
          kind="not-connected"
          title={notConnected.title}
          {...(notConnected.detail ? { detail: notConnected.detail } : {})}
          {...(notConnected.action ? { action: notConnected.action } : {})}
        />
      ) : (
        body(content, isEmptyCentered)
      )}
    </Tile>
  );
}
