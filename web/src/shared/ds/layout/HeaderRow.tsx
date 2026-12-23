import { Box } from '@mantine/core';
import { IconDots } from '@tabler/icons-react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { pick } from '../internal/pick';
import { foldFor, px } from './boardFit';
import classes from './HeaderRow.module.css';

interface HeaderRowProperties {
  /**
  Where you are: the clock and the date, or the way back and the title. It
  keeps at least `room`, and its whole width while the controls can fold.
  */
  lead: ReactNode;
  /**
  The least room the lead needs, in rem.
  */
  room: number;
  /**
  What the screen says about itself, kept in the row at every width: the
  sound pill, a parent's PIN, the lock.
  */
  status?: ReactNode;
  /**
  What can be done here, the page's own (Add goal). It stays in the row
  until the lead would get less than `room`, then folds into More too.
  */
  actions?: ReactNode;
  /**
  The controls: Arrange, a page's note, the screen's switches, Admin. They
  fold under one More button first, as soon as the lead would be cut.
  */
  tools?: ReactNode;
}

/**
The width of a row of things laid out one after the other, measured off the
things themselves, so it is the same whether they sit in a row or wrap in a menu.
*/
function rowWidth(box: HTMLElement | null, gap: number): number {
  if (!box) return 0;
  const parts = [...box.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['part'] === undefined && child.offsetWidth > 0,
  );
  const sum = parts.reduce((total, part) => total + part.offsetWidth, 0);
  return parts.length === 0 ? 0 : sum + gap * (parts.length - 1);
}

/**
How wide the lead is with nothing cut: the title wins, so the controls fold
before it is shortened. Read by laying it out at its own width for a moment.
*/
function wholeWidth(lead: HTMLElement | null): number {
  if (!lead) return 0;
  const { flex, width } = lead.style;
  lead.style.flex = 'none';
  lead.style.width = 'max-content';
  const whole = lead.offsetWidth;
  lead.style.flex = flex;
  lead.style.width = width;
  return whole;
}

/**
The top line of a screen, one row at every width: the lead, the status, the
page's actions, then the controls. The controls fold under one More button
as soon as the lead would be cut; the actions join them only when the lead
would get less than `room`; the status never folds. Nothing wraps onto a
second line, and a lead with less room than it needs is cut at its own box.
*/
export function HeaderRow({ lead, room, status, actions, tools }: HeaderRowProperties) {
  const row = useRef<HTMLDivElement>(null);
  const leading = useRef<HTMLDivElement>(null);
  const kept = useRef<HTMLDivElement>(null);
  const acting = useRef<HTMLDivElement>(null);
  const folding = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const [fold, setFold] = useState<'none' | 'tools' | 'all'>('none');
  const [isOpen, setIsOpen] = useState(false);
  const panelId = useId();
  const isFolded = fold !== 'none';

  // Measured on size and on what is in the row changing, not on every render:
  // a wall's clock ticks.
  useLayoutEffect(() => {
    const line = row.current;
    if (!line) return undefined;
    const read = () => {
      const gap = px(getComputedStyle(line).columnGap);
      const rem = px(getComputedStyle(document.documentElement).fontSize) || 16;
      const inner = px(getComputedStyle(folding.current ?? line).columnGap);
      setFold(
        foldFor({
          row: line.clientWidth,
          gap,
          room: room * rem,
          whole: wholeWidth(leading.current),
          status: kept.current?.offsetWidth ?? 0,
          actions: rowWidth(acting.current, inner),
          tools: rowWidth(folding.current, inner),
          // The More button before it is drawn: a md icon button.
          more: more.current?.offsetWidth ?? rem * 2.75,
        }),
      );
    };
    read();
    const sizes = new ResizeObserver(read);
    const watch = () => {
      sizes.disconnect();
      sizes.observe(line);
      for (const box of [leading.current, kept.current, acting.current, folding.current]) {
        if (!box) continue;
        sizes.observe(box);
        for (const child of box.children) sizes.observe(child);
      }
    };
    watch();
    const changes = new MutationObserver(() => {
      watch();
      read();
    });
    changes.observe(line, { childList: true, subtree: true });
    return () => {
      sizes.disconnect();
      changes.disconnect();
    };
  }, [room]);

  const isShown = isFolded && isOpen;
  useEffect(() => {
    if (!isShown) return undefined;
    const away = (event: PointerEvent) => {
      if (event.target instanceof Node && row.current?.contains(event.target)) return;
      setIsOpen(false);
    };
    const key = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') return;
      setIsOpen(false);
      more.current?.focus();
    };
    document.addEventListener('pointerdown', away);
    document.addEventListener('keydown', key);
    return () => {
      document.removeEventListener('pointerdown', away);
      document.removeEventListener('keydown', key);
    };
  }, [isShown]);

  const doing = actions ? (
    <Box ref={acting} className={pick(classes, 'actions')} data-part="actions">
      {actions}
    </Box>
  ) : null;
  return (
    <Box ref={row} className={pick(classes, 'row')} mod={{ folded: isFolded }}>
      <Box ref={leading} className={pick(classes, 'lead')}>
        {lead}
      </Box>
      {status ? (
        <Box ref={kept} className={pick(classes, 'status')}>
          {status}
        </Box>
      ) : null}
      {fold === 'all' ? null : doing}
      {isFolded ? (
        <IconButton
          ref={more}
          kind="soft"
          size="md"
          label="More"
          icon={IconDots}
          isActive={isOpen}
          aria-expanded={isOpen}
          aria-controls={panelId}
          className={pick(classes, 'more')}
          onClick={() => {
            setIsOpen((was) => !was);
          }}
        />
      ) : null}
      <Box
        ref={folding}
        id={panelId}
        className={pick(classes, 'tools')}
        mod={{ open: isShown }}
        {...(isFolded && { role: 'group', 'aria-label': 'More' })}
      >
        {fold === 'all' ? doing : null}
        {tools}
      </Box>
    </Box>
  );
}
