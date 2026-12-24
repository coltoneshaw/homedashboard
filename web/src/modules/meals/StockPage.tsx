import {
  Checkbox,
  Group,
  NumberInput,
  SegmentedControl,
  SimpleGrid,
  Stack,
  TextInput,
} from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useState } from 'react';
import { Page } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { Button, Callout, pick, StockList, Tile } from '@/shared/ds';
import classes from './StockPage.module.css';
import { places, useStock, useStockActions } from './useStock';

/**
What we have in the house: the freezer, the fridge and the pantry. Made to
use from a phone or laptop as well as the wall: add something by name,
place and how many, then count it up or down. Things marked as a ready
dinner can be picked when planning a day.
*/
export function StockPage() {
  // The places stack in one column below this width, and the page scrolls.
  const isPhone = useMediaQuery('(max-width: 62em)', false, { getInitialValueInEffect: false });
  const stock = useStock();
  const { add, use, more, failure } = useStockActions();
  const [name, setName] = useState('');
  const [place, setPlace] = useState<(typeof places)[number]>('Freezer');
  const [count, setCount] = useState<number | string>(1);
  const [isMeal, setIsMeal] = useState(true);

  const submit = () => {
    const trimmed = name.trim();
    if (trimmed === '') return;
    add({
      name: trimmed,
      place,
      count: typeof count === 'number' && count > 0 ? count : 1,
      isMeal,
    });
    setName('');
    setCount(1);
  };

  return (
    <Page>
      <Stack gap="md" flex={1}>
        <Tile label="Add something" tone="sun" h="auto">
          <Group gap="sm" align="flex-end">
            <TextInput
              label="What is it"
              placeholder="Frozen lasagna"
              flex={1}
              miw="12em"
              value={name}
              onChange={(event) => {
                setName(event.currentTarget.value);
              }}
              onKeyDown={(event) => {
                if (event.key === 'Enter') submit();
              }}
            />
            <SegmentedControl
              aria-label="Where it is kept"
              data={[...places]}
              value={place}
              onChange={(value) => {
                const chosen = places.find((candidate) => candidate === value);
                if (chosen) setPlace(chosen);
              }}
            />
            <NumberInput
              label="How many"
              min={1}
              max={999}
              allowDecimal={false}
              w="7em"
              classNames={{ input: pick(classes, 'touch') }}
              value={count}
              onChange={setCount}
            />
            <Checkbox
              label="A ready dinner"
              classNames={{ root: pick(classes, 'touchRow') }}
              checked={isMeal}
              onChange={(event) => {
                setIsMeal(event.currentTarget.checked);
              }}
            />
            <Button onClick={submit} disabled={name.trim() === ''}>
              Add to stock
            </Button>
          </Group>
        </Tile>

        {failure ? <Callout kind="error" title={failure.message} /> : null}

        <QueryState query={stock} errorTitle="Could not load what is in the house">
          {(items) => (
            <SimpleGrid
              cols={{ base: 1, md: 3 }}
              spacing="md"
              flex={1}
              className={pick(classes, 'places')}
            >
              {places.map((where) => (
                <StockList
                  key={where}
                  label={where}
                  items={items
                    .filter((item) => item.place === where)
                    .map((item) => ({ id: String(item.id), name: item.name, count: item.count }))}
                  isGrowing={isPhone}
                  onUse={use}
                  onMore={more}
                />
              ))}
            </SimpleGrid>
          )}
        </QueryState>
      </Stack>
    </Page>
  );
}
