import { expoFilePicker } from '@/services/file-picker-expo';
import { stubFilePicker } from '@/services/file-picker-stub';
import type { FilePicker } from '@/services/file-picker-types';

export type { FilePicker };

let overridePicker: FilePicker | null = null;

function isJest(): boolean {
  return process.env.JEST_WORKER_ID !== undefined;
}

export function getFilePicker(): FilePicker {
  if (overridePicker) {
    return overridePicker;
  }
  // Jest has no system picker. Expo web uses the same SDK 58 pickers as native.
  if (isJest()) {
    return stubFilePicker;
  }
  return expoFilePicker;
}

export function setFilePickerForTests(picker: FilePicker | null): void {
  overridePicker = picker;
}
