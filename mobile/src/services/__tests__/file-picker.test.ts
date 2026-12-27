import { getFilePicker, setFilePickerForTests } from '@/services/file-picker';
import { stubJpegFile, stubPdfFile, stubPngFile } from '@/services/file-picker-stub';
import {
  blobFromBytes,
  FilePickError,
  pickedFileFromBlob,
  sniffContentType,
} from '@/services/picked-file';

describe('file picker', () => {
  afterEach(() => {
    setFilePickerForTests(null);
  });

  it('sniffs JPEG, PNG and PDF magic bytes', () => {
    expect(sniffContentType(Uint8Array.from([0xff, 0xd8, 0xff, 0x01]))).toBe('image/jpeg');
    expect(
      sniffContentType(Uint8Array.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a])),
    ).toBe('image/png');
    expect(sniffContentType(Uint8Array.from([0x25, 0x50, 0x44, 0x46]))).toBe('application/pdf');
    expect(sniffContentType(Uint8Array.from([0x00, 0x01]))).toBeNull();
  });

  it('rejects a PDF when the photo picker allows only JPEG and PNG', async () => {
    const blob = blobFromBytes(Uint8Array.from([0x25, 0x50, 0x44, 0x46]), 'application/pdf');
    await expect(
      pickedFileFromBlob({
        uri: 'stub://meter.pdf',
        fileName: 'meter.pdf',
        blob,
        allowPdf: false,
      }),
    ).rejects.toMatchObject({ code: 'unsupported_type' });
  });

  it('uses the jest stub so tests never open a system dialog', async () => {
    const photo = await getFilePicker().pickPhoto();
    const document = await getFilePicker().pickDocument();
    expect(photo?.contentType).toBe('image/jpeg');
    expect(photo?.byteSize).toBe(4);
    expect(document?.contentType).toBe('application/pdf');
    expect(document?.byteSize).toBe(4);
  });

  it('lets a test replace the picker', async () => {
    setFilePickerForTests({
      pickPhoto: async () => null,
      pickDocument: async () => stubPdfFile(),
    });
    await expect(getFilePicker().pickPhoto()).resolves.toBeNull();
    await expect(getFilePicker().pickDocument()).resolves.toEqual(
      expect.objectContaining({ contentType: 'application/pdf' }),
    );
  });

  it('builds a picked JPEG from fixture bytes', async () => {
    const file = await stubJpegFile();
    expect(file.contentType).toBe('image/jpeg');
    expect(file.blob.size).toBe(file.byteSize);
  });

  it('builds a picked PNG from fixture bytes', async () => {
    const file = await stubPngFile();
    expect(file.contentType).toBe('image/png');
    expect(file.blob.size).toBe(file.byteSize);
  });

  it('exposes FilePickError codes', () => {
    expect(new FilePickError('too_large').code).toBe('too_large');
  });
});
