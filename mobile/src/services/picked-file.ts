export const maxFileBytes = 20_971_520;

export const photoContentTypes = ['image/jpeg', 'image/png'] as const;
export const documentContentTypes = ['image/jpeg', 'image/png', 'application/pdf'] as const;

export type PhotoContentType = (typeof photoContentTypes)[number];
export type DocumentContentType = (typeof documentContentTypes)[number];

export type PickedFile = {
  uri: string;
  fileName: string | null;
  contentType: DocumentContentType;
  byteSize: number;
  blob: Blob;
};

export class FilePickError extends Error {
  readonly code: 'unsupported_type' | 'too_large' | 'empty' | 'unreadable';

  constructor(code: FilePickError['code']) {
    super(`file pick failed: ${code}`);
    this.name = 'FilePickError';
    this.code = code;
  }
}

export function isPhotoContentType(value: string): value is PhotoContentType {
  return (photoContentTypes as readonly string[]).includes(value);
}

export function isDocumentContentType(value: string): value is DocumentContentType {
  return (documentContentTypes as readonly string[]).includes(value);
}

export function sniffContentType(bytes: Uint8Array): DocumentContentType | null {
  if (bytes.length >= 3 && bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff) {
    return 'image/jpeg';
  }
  if (
    bytes.length >= 8 &&
    bytes[0] === 0x89 &&
    bytes[1] === 0x50 &&
    bytes[2] === 0x4e &&
    bytes[3] === 0x47 &&
    bytes[4] === 0x0d &&
    bytes[5] === 0x0a &&
    bytes[6] === 0x1a &&
    bytes[7] === 0x0a
  ) {
    return 'image/png';
  }
  if (
    bytes.length >= 4 &&
    bytes[0] === 0x25 &&
    bytes[1] === 0x50 &&
    bytes[2] === 0x44 &&
    bytes[3] === 0x46
  ) {
    return 'application/pdf';
  }
  return null;
}

export async function blobBytes(blob: Blob): Promise<Uint8Array> {
  return new Uint8Array(await blob.arrayBuffer());
}

export function blobFromBytes(bytes: Uint8Array, type: string): Blob {
  const copy = new Uint8Array(bytes.byteLength);
  copy.set(bytes);
  return new Blob([copy], { type });
}

export async function blobToDataUri(blob: Blob): Promise<string> {
  const bytes = await blobBytes(blob);
  let binary = '';
  const chunk = 0x8000;
  for (let offset = 0; offset < bytes.byteLength; offset += chunk) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunk));
  }
  const mime = blob.type || 'application/octet-stream';
  return `data:${mime};base64,${btoa(binary)}`;
}

export async function pickedFileFromBlob(input: {
  uri: string;
  fileName: string | null;
  blob: Blob;
  allowPdf: boolean;
}): Promise<PickedFile> {
  const bytes = await blobBytes(input.blob);
  if (bytes.byteLength < 1) {
    throw new FilePickError('empty');
  }
  if (bytes.byteLength > maxFileBytes) {
    throw new FilePickError('too_large');
  }
  const sniffed = sniffContentType(bytes);
  if (sniffed === null) {
    throw new FilePickError('unsupported_type');
  }
  if (!input.allowPdf && sniffed === 'application/pdf') {
    throw new FilePickError('unsupported_type');
  }
  if (!input.allowPdf && !isPhotoContentType(sniffed)) {
    throw new FilePickError('unsupported_type');
  }
  return {
    uri: input.uri,
    fileName: input.fileName,
    contentType: sniffed,
    byteSize: bytes.byteLength,
    blob: input.blob,
  };
}

export async function blobFromUri(uri: string, webFile?: Blob): Promise<Blob> {
  if (webFile) {
    return webFile;
  }
  try {
    const response = await fetch(uri);
    if (!response.ok && response.status !== 0) {
      throw new FilePickError('unreadable');
    }
    return await response.blob();
  } catch (error) {
    if (error instanceof FilePickError) {
      throw error;
    }
    throw new FilePickError('unreadable');
  }
}
