import {
  readingPhotoRefusal,
  readingPhotoRefusalFromUnknown,
} from '@/features/meters/reading-photo';
import { stubJpegFile, stubPdfFile, stubPngFile } from '@/services/file-picker-stub';
import { ObjectTransferError } from '@/services/object-upload';
import { maxFileBytes } from '@/services/picked-file';

describe('reading photo refusal', () => {
  it('accepts JPEG and PNG and refuses PDF', async () => {
    expect(readingPhotoRefusal(await stubJpegFile())).toBeNull();
    expect(readingPhotoRefusal(await stubPngFile())).toBeNull();
    expect(readingPhotoRefusal(await stubPdfFile())).toBe('pdf');
  });

  it('refuses a photo larger than 20 MB', async () => {
    const jpeg = await stubJpegFile();
    expect(readingPhotoRefusal({ ...jpeg, byteSize: maxFileBytes + 1 })).toBe('too_large');
  });

  it('maps a rejected completion reason to the prohibition that fired', () => {
    expect(
      readingPhotoRefusalFromUnknown(
        new ObjectTransferError('rejected', { rejectReason: 'photo must be JPEG or PNG' }),
      ),
    ).toBe('pdf');
    expect(
      readingPhotoRefusalFromUnknown(
        new ObjectTransferError('rejected', { rejectReason: 'photo is larger than 20 MB' }),
      ),
    ).toBe('too_large');
  });
});
