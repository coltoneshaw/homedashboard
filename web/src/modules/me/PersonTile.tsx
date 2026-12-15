import { Modal } from '@mantine/core';
import { useState } from 'react';
import { OffBoard } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { PersonCard, Segments } from '@/shared/ds';
import { sampleCards } from './cardFixtures';
import { useTodos } from './todosStore';

/**
How many tasks a person's card lists; the rest are behind their name.
*/
const cardLimit = 3;

/**
One person's card on a board, in their colour: what is left for them today
and one goal. Their name opens the whole list.
*/
export function PersonTile({ settings }: WidgetProperties<{ personId: number }>) {
  const { todos, toggle } = useTodos();
  const [isOpen, setIsOpen] = useState(false);
  const card = sampleCards.find((candidate) => candidate.id === settings.personId);
  if (!card) return null;
  const mine = todos[card.id] ?? [];
  return (
    <>
      <PersonCard
        name={card.name}
        color={card.color}
        todos={mine}
        onToggle={toggle}
        limit={cardLimit}
        onOpen={() => {
          setIsOpen(true);
        }}
        goal={card.goal.text}
        goalDrawing={
          <Segments
            total={card.goal.total}
            filled={card.goal.filled}
            label={card.goal.text}
            size="sm"
          />
        }
      />
      <OffBoard>
        <Modal
          opened={isOpen}
          onClose={() => {
            setIsOpen(false);
          }}
          title={`Everything for ${card.name} today`}
          size="lg"
          centered
        >
          <PersonCard name={card.name} color={card.color} todos={mine} onToggle={toggle} />
        </Modal>
      </OffBoard>
    </>
  );
}
