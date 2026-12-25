import { completeObject, getObject } from '@/api/generated';
import type { ObjectCompletion, PresignedUpload } from '@/api/generated/models';

const objectIdInUrl =
  /\/objects\/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})/;

export class ObjectTransferError extends Error {
  readonly code:
    'put_failed' | 'completion_failed' | 'rejected' | 'download_failed' | 'missing_object';
  readonly status: number | undefined;
  readonly rejectReason: string | undefined;

  constructor(
    code: ObjectTransferError['code'],
    options?: { status?: number; rejectReason?: string },
  ) {
    super(`object transfer failed: ${code}`);
    this.name = 'ObjectTransferError';
    this.code = code;
    this.status = options?.status;
    this.rejectReason = options?.rejectReason;
  }
}

export function objectIdFromUpload(upload: PresignedUpload): string {
  const match = objectIdInUrl.exec(upload.url);
  const objectId = match?.[1];
  if (!objectId) {
    throw new ObjectTransferError('missing_object');
  }
  return objectId;
}

function putHeaders(upload: PresignedUpload): Headers {
  const headers = new Headers();
  for (const [name, value] of Object.entries(upload.headers ?? {})) {
    const lower = name.toLowerCase();
    // Browsers forbid setting Content-Length; the body size is the signed length.
    if (lower === 'content-length' || lower === 'host') {
      continue;
    }
    headers.set(name, value);
  }
  return headers;
}

export async function putPresigned(upload: PresignedUpload, body: Blob): Promise<void> {
  if (upload.method !== 'PUT') {
    throw new ObjectTransferError('put_failed');
  }
  const response = await fetch(upload.url, {
    method: 'PUT',
    headers: putHeaders(upload),
    body,
  });
  if (!response.ok) {
    throw new ObjectTransferError('put_failed', { status: response.status });
  }
}

export async function completeUploadedObject(objectId: string): Promise<ObjectCompletion> {
  const result = await completeObject(objectId);
  if (result.status !== 200) {
    throw new ObjectTransferError('completion_failed', { status: result.status });
  }
  if (result.data.status === 'rejected') {
    throw new ObjectTransferError('rejected', {
      status: 200,
      rejectReason: result.data.reject_reason,
    });
  }
  if (result.data.status !== 'committed') {
    throw new ObjectTransferError('completion_failed', { status: 200 });
  }
  return result.data;
}

export async function uploadAndComplete(
  upload: PresignedUpload,
  objectId: string,
  body: Blob,
): Promise<ObjectCompletion> {
  await putPresigned(upload, body);
  return completeUploadedObject(objectId);
}

export async function downloadObject(objectId: string): Promise<Blob> {
  const result = await getObject(objectId);
  if (result.status !== 200 || !(result.data instanceof Blob)) {
    throw new ObjectTransferError('download_failed', { status: result.status });
  }
  return result.data;
}

export async function blobsEqual(left: Blob, right: Blob): Promise<boolean> {
  if (left.size !== right.size) {
    return false;
  }
  const [a, b] = await Promise.all([left.arrayBuffer(), right.arrayBuffer()]);
  const leftBytes = new Uint8Array(a);
  const rightBytes = new Uint8Array(b);
  return leftBytes.every((value, index) => value === rightBytes[index]);
}
