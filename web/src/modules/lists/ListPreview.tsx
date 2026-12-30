import { ThingList } from '@/shared/ds';

/**
What the gallery draws for a list: a few rows of a list a parent might make.
*/
export function ListPreview() {
  return (
    <ThingList
      words={{
        label: 'Packing',
        noun: 'packing',
        left: (count) => `${count} to go`,
        none: 'All done',
        countLabel: 'packing to go',
      }}
      items={[
        { id: '1', name: 'Sunscreen', isDone: false },
        { id: '2', name: 'Swimsuits', detail: 'One each', isDone: false },
        { id: '3', name: 'Chargers', isDone: true },
      ]}
      onToggle={() => undefined}
    />
  );
}
