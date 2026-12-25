import { attachPaymentReceipt, createDocument } from '@/api/generated';
import type {
  CreateDocumentRequest,
  DocumentWriteResult,
  FileWriteResult,
} from '@/api/generated/models';
import {
  ObjectTransferError,
  objectIdFromUpload,
  uploadAndComplete,
} from '@/services/object-upload';
import type { PickedFile } from '@/services/picked-file';

export class FileCommandError extends Error {
  readonly status: number;

  constructor(status: number) {
    super(`file command failed: ${status}`);
    this.name = 'FileCommandError';
    this.status = status;
  }
}

export async function attachReceiptAndUpload(
  apartmentId: string,
  month: string,
  file: PickedFile,
): Promise<FileWriteResult> {
  const started = await attachPaymentReceipt(apartmentId, month, {
    content_type: file.contentType,
    byte_size: file.byteSize,
  });
  if (started.status !== 200) {
    throw new FileCommandError(started.status);
  }
  const upload = started.data.upload;
  if (!upload) {
    throw new ObjectTransferError('missing_object');
  }
  await uploadAndComplete(upload, objectIdFromUpload(upload), file.blob);
  return started.data;
}

export async function createDocumentAndUpload(
  apartmentId: string,
  request: Omit<CreateDocumentRequest, 'file'>,
  file: PickedFile,
): Promise<DocumentWriteResult> {
  const started = await createDocument(apartmentId, {
    ...request,
    file: {
      content_type: file.contentType,
      byte_size: file.byteSize,
    },
  });
  if (started.status !== 201) {
    throw new FileCommandError(started.status);
  }
  const upload = started.data.upload;
  if (!upload) {
    throw new ObjectTransferError('missing_object');
  }
  await uploadAndComplete(upload, objectIdFromUpload(upload), file.blob);
  return started.data;
}
