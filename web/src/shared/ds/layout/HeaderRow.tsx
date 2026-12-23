import { Box } from '@mantine/core';
import { IconDots } from '@tabler/icons-react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { pick } from '../internal/pick';
import { canToolsFit, px } from './boardFit';
import classes from './HeaderRow.module.css';

interface HeaderRowProperties {
  /**
  Where you are: the clock and the date, or the way back and the title. It
  shrinks first, down to `room`.
  */
  lead: ReactNode;
  /**
  The least room the lead needs beside the controls, in rem.
  */
  room: number;
  /**
  What the screen says about itself and keeps in the row at every width: the sound pill.
  */
  status?: ReactNode;
  /**
  The controls: Arrange, the page's buttons and the shell's. When they do not
  fit beside the lead they fold under one More button.
  */
  tools?: ReactNode;
}

/**
The width of a row of things laid out one after the other, measured off the
things themselves, so it is the same whether they sit in a row or wrap in a menu.
*/
function rowWidth(box: HTMLElement, gap: number): number {
  const parts = [...box.children].filter(
    (child): child is HTMLElement => child instanceof HTMLElement && child.offsetWidth > 0,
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
The top line of a screen, one row at every width: the lead, then the status,
then the controls. Controls that do not fit fold under one More button, the
way the dock folds its pages under Pages, and are never wrapped onto a second line.
*/
export function HeaderRow({ lead, room, status, tools }: HeaderRowProperties) {
  const row = useRef<HTMLDivElement>(null);
  const leading = useRef<HTMLDivElement>(null);
  const kept = useRef<HTMLDivElement>(null);
  const folding = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const [isFolded, setIsFolded] = useState(false);
  const [isOpen, setIsOpen] = useState(false);
  const panelId = useId();

  useLayoutEffect(() => {
    const line = row.current;
    const box = folding.current;
    if (!line || !box) return undefined;
    const read = () => {
      const gap = px(getComputedStyle(line).columnGap);
      const rem = px(getComputedStyle(document.documentElement).fontSize) || 16;
      const toolsGap = px(getComputedStyle(box).columnGap);
      const isFitting = canToolsFit({
        row: line.clientWidth,
        room: Math.max(room * rem, wholeWidth(leading.current)),
        status: kept.current?.offsetWidth ?? 0,
        tools: rowWidth(box, toolsGap),
        gap,
      });
      setIsFolded(!isFitting);
    };
    read();
    const observer = new ResizeObserver(read);
    observer.observe(line);
    observer.observe(box);
    for (const child of box.children) observer.observe(child);
    return () => {
      observer.disconnect();
    };
  }, [room, tools]);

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
        {tools}
      </Box>
    </Box>
  );
}
