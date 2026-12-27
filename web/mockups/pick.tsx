// Prototype for task t952: three calm ways to pick one of many grouped choices.
// Not part of the app. Open /mockups/pick.html?v=1&step=0 (&wall=1 at the wall).
import '@mantine/core/styles.css';
import '@fontsource-variable/fredoka';
import '@fontsource-variable/nunito';
import { Box, Collapse, Divider, Group, Select, Stack, TextInput } from '@mantine/core';
import { IconArrowLeft, IconChevronDown, IconChevronRight, IconSearch } from '@tabler/icons-react';
import { StrictMode, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Dialog, everyday, Icon, IconButton, PressRow, Text, ThemedMantine } from '@/shared/ds';

const GROUPS: [string, string[]][] = [
  ['Everyday', ['Groceries', 'Eating out', 'Coffee', 'Snacks', 'Lunches']],
  ['Home', ['Rent', 'Repairs', 'Garden', 'Cleaning', 'Furniture']],
  ['Family', ['Pocket money', 'Clubs', 'Lessons', 'Sports', 'Camp']],
  ['Transport', ['Fuel', 'Parking', 'Train', 'Insurance', 'Tolls']],
  ['Health', ['Doctor', 'Dentist', 'Glasses', 'Pharmacy', 'Gym']],
  ['Saving', ['Emergency fund', 'Rainy day', 'House fund', 'College', 'Retirement']],
  ['Holidays', ['Summer trip', 'Flights', 'Hotels', 'Camping', 'Ski trip']],
  ['Kids', ['School', 'Clothes', 'Shoes', 'Toys', 'Haircuts']],
  ['Gifts', ['Birthdays', 'Holidays', 'Weddings', 'Christmas', 'Charity']],
  ['Bills', ['Power', 'Water', 'Internet', 'Phone', 'Trash']],
  ['Fun', ['Games', 'Movies', 'Music', 'Books', 'Hobbies']],
  ['Giving', ['Church', 'School fund', 'Food bank', 'Friends', 'Other']],
];

const params = new URLSearchParams(location.search);
const version = params.get('v') ?? '1';
const step = params.get('step') ?? '0';
if (params.get('wall') === '1') document.documentElement.setAttribute('data-wall', '');

function Row({ label, count }: { label: string; count?: number }) {
  return (
    <PressRow onClick={() => undefined} style={{ width: '100%' }}>
      <Group justify="space-between" wrap="nowrap" w="100%">
        <Text>{label}</Text>
        {count === undefined ? null : (
          <Group gap="xs" wrap="nowrap">
            <Text tone="quiet">{count}</Text>
            <Icon of={IconChevronRight} size="sm" tone="quiet" />
          </Group>
        )}
      </Group>
    </PressRow>
  );
}

function Rows({ items }: { items: { label: string; count?: number }[] }) {
  return (
    <Stack gap={0}>
      {items.map((item, index) => (
        <Box key={item.label}>
          {index === 0 ? null : <Divider />}
          <Row {...item} />
        </Box>
      ))}
    </Stack>
  );
}

function TwoSteps() {
  if (step === '0')
    return (
      <Dialog opened onClose={() => undefined} title="Which category?" size="lg" centered>
        <Rows items={GROUPS.map(([group, items]) => ({ label: group, count: items.length }))} />
      </Dialog>
    );
  return (
    <Dialog
      opened
      onClose={() => undefined}
      size="lg"
      centered
      title={
        <Group gap="sm" wrap="nowrap">
          <IconButton label="Back" icon={IconArrowLeft} kind="ghost" onClick={() => undefined} />
          <span>Saving</span>
        </Group>
      }
    >
      <Rows items={(GROUPS[5]?.[1] ?? []).map((label) => ({ label }))} />
    </Dialog>
  );
}

function OneField() {
  const [value, setValue] = useState<string | null>(null);
  return (
    <Dialog opened onClose={() => undefined} title="Which category?" size="lg" centered>
      <Stack gap="md" pb={step === '0' ? 'md' : 380}>
        <Select
          aria-label="Category"
          placeholder="Search categories"
          leftSection={<Icon of={IconSearch} size="sm" tone="quiet" />}
          data={GROUPS.map(([group, items]) => ({ group, items }))}
          value={value}
          onChange={setValue}
          searchable
          defaultDropdownOpened={step !== '0'}
          maxDropdownHeight={360}
          comboboxProps={{ withinPortal: false }}
        />
      </Stack>
    </Dialog>
  );
}

function Folded() {
  const [open, setOpen] = useState(step === '0' ? '' : 'Saving');
  return (
    <Dialog opened onClose={() => undefined} title="Which category?" size="lg" centered>
      <Stack gap="md">
        <TextInput aria-label="Search" placeholder="Search" leftSection={<Icon of={IconSearch} size="sm" tone="quiet" />} />
        <Stack gap={0}>
          {GROUPS.map(([group, items], index) => (
            <Box key={group}>
              {index === 0 ? null : <Divider />}
              <PressRow aria-expanded={open === group} onClick={() => { setOpen(open === group ? '' : group); }} style={{ width: '100%' }}>
                <Group justify="space-between" wrap="nowrap" w="100%">
                  <Text kind={open === group ? 'strong' : 'body'}>{group}</Text>
                  <Group gap="xs" wrap="nowrap">
                    <Text tone="quiet">{items.length}</Text>
                    <Icon of={open === group ? IconChevronDown : IconChevronRight} size="sm" tone="quiet" />
                  </Group>
                </Group>
              </PressRow>
              <Collapse expanded={open === group} transitionDuration={0}>
                <Box pl="xl" pb="xs">
                  <Rows items={items.map((label) => ({ label }))} />
                </Box>
              </Collapse>
            </Box>
          ))}
        </Stack>
      </Stack>
    </Dialog>
  );
}

const root = document.querySelector('#root');
if (root)
  createRoot(root).render(
    <StrictMode>
      <ThemedMantine surface={everyday}>
        {version === '1' ? <TwoSteps /> : version === '2' ? <OneField /> : <Folded />}
      </ThemedMantine>
    </StrictMode>,
  );
