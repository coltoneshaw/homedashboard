import {
  DayCards,
  DinnerBlock,
  GroceryList,
  MealCard,
  MealWeek,
  StockList,
  Tile,
} from '@/shared/ds';

/**
What the gallery draws for Dinner tonight: made up, and it asks the server for nothing.
*/
export function TonightPreview() {
  return <DinnerBlock title="Chicken fajitas" facts={['30 minutes']} serveTime="17:30" />;
}

/**
What the gallery draws for Dinners this week.
*/
export function WeekPreview() {
  return (
    <MealWeek
      days={[
        { date: '1', weekday: 'Tonight', isToday: true, dinner: { title: 'Chicken fajitas' } },
        { date: '2', weekday: 'Tue', dinner: { title: 'Pasta bake' } },
        { date: '3', weekday: 'Wed' },
      ]}
    />
  );
}

/**
What the gallery draws for the dinner cards.
*/
export function DinnerCardsPreview() {
  return (
    <Tile tone="group" name="The week's dinners" isGrowing>
      <DayCards>
        <MealCard
          day="Mon, Dec 14"
          isToday
          meal={{ title: 'Chicken fajitas', note: '30 minutes', serveTime: '17:30' }}
        />
        <MealCard day="Tue, Dec 15" meal={{ title: 'Pasta bake', note: '45 minutes' }} />
        <MealCard day="Wed, Dec 16" />
      </DayCards>
    </Tile>
  );
}

/**
What the gallery draws for the grocery list.
*/
export function GroceriesPreview() {
  return (
    <GroceryList
      items={[
        { id: '1', name: 'Tortillas', detail: '2 packs', store: 'Costco', isGot: false },
        { id: '2', name: 'Peppers', detail: '3', isGot: false },
        { id: '3', name: 'Milk', detail: '1 gal', isGot: true },
      ]}
      onToggle={() => undefined}
    />
  );
}

/**
What the gallery draws for Meals in stock.
*/
export function StockPreview() {
  return (
    <StockList
      hint="Ready to heat"
      items={[
        { id: '1', name: 'Chili', count: 2 },
        { id: '2', name: 'Lasagna', count: 1 },
      ]}
    />
  );
}
