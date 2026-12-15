import { Dialog } from '../base/Dialog';
import { FacePicker } from './FacePicker';

interface WhoDialogProperties {
  opened: boolean;
  /**
  The question: "Who did it?", "Who is asking?".
  */
  title: string;
  people: readonly { id: number; name: string; color: string }[];
  /**
  Called with the person tapped. The dialog closes itself afterwards.
  */
  onPick: (personId: number) => void;
  onClose: () => void;
}

/**
Asks which of the family something is for, with faces to tap: who finished
the job that was up for grabs, who is asking for the film. One question, one
tap, and it closes. A tile that opens one puts it in `OffBoard`.
*/
export function WhoDialog({ opened, title, people, onPick, onClose }: WhoDialogProperties) {
  return (
    <Dialog opened={opened} onClose={onClose} title={title} size="xl" centered>
      <FacePicker
        people={people}
        onPick={(personId) => {
          onPick(personId);
          onClose();
        }}
      />
    </Dialog>
  );
}
