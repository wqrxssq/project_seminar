import type { PickedFile } from '@/services/picked-file';

export type FilePicker = {
  pickPhoto: () => Promise<PickedFile | null>;
  pickDocument: () => Promise<PickedFile | null>;
};
