import qrcode from 'qrcode-generator';
import { Button, Dialog, Text } from '@/shared/ds';

/**
"Send to my phone": a code to scan that opens the grocery list. A phone that is not
enrolled lands on the normal sign-in.
*/
export function PhoneDialog({
  opened,
  onClose,
  address,
}: {
  opened: boolean;
  onClose: () => void;
  address: string;
}) {
  return (
    <Dialog opened={opened} onClose={onClose} title="Send to my phone">
      <Text>Scan to open on your phone</Text>
      {address === '' ? null : <Code address={address} />}
      <Button kind="quiet" onClick={onClose}>
        Close
      </Button>
    </Dialog>
  );
}

function Code({ address }: { address: string }) {
  const code = qrcode(0, 'M');
  code.addData(address);
  code.make();
  const size = code.getModuleCount();
  const cells: string[] = [];
  for (let row = 0; row < size; row++) {
    for (let col = 0; col < size; col++) {
      if (code.isDark(row, col)) cells.push(`M${col},${row}h1v1h-1z`);
    }
  }
  return (
    <svg
      role="img"
      aria-label="Code for the grocery list"
      viewBox={`-2 -2 ${size + 4} ${size + 4}`}
      width={240}
      height={240}
      shapeRendering="crispEdges"
      style={{ display: 'block', margin: '0 auto', maxWidth: '100%' }}
    >
      <rect x={-2} y={-2} width={size + 4} height={size + 4} fill="var(--mantine-color-white)" />
      <path d={cells.join('')} fill="var(--mantine-color-black)" />
    </svg>
  );
}
