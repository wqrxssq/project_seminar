import type { FilePicker } from '@/services/file-picker-types';
import { blobFromBytes, pickedFileFromBlob, type PickedFile } from '@/services/picked-file';

const jpegBytes = Uint8Array.from([0xff, 0xd8, 0xff, 0x01]);
const pngBytes = Uint8Array.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
const pdfBytes = Uint8Array.from([0x25, 0x50, 0x44, 0x46]);

async function fixture(
  bytes: Uint8Array,
  fileName: string,
  mime: string,
  allowPdf: boolean,
): Promise<PickedFile> {
  const blob = blobFromBytes(bytes, mime);
  return pickedFileFromBlob({
    uri: `stub://${fileName}`,
    fileName,
    blob,
    allowPdf,
  });
}

export const stubJpegFile = (): Promise<PickedFile> =>
  fixture(jpegBytes, 'reading.jpg', 'image/jpeg', false);

export const stubPngFile = (): Promise<PickedFile> =>
  fixture(pngBytes, 'reading.png', 'image/png', false);

export const stubPdfFile = (): Promise<PickedFile> =>
  fixture(pdfBytes, 'receipt.pdf', 'application/pdf', true);

export const stubFilePicker: FilePicker = {
  pickPhoto: () => stubJpegFile(),
  pickDocument: () => stubPdfFile(),
};
