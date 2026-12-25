import { deleteDocument, listDocuments } from '@/api/generated';
import type {
  CreateDocumentRequestType,
  CreateDocumentRequestVisibility,
  Document,
} from '@/api/generated/models';
import { documentFileRefusal } from '@/features/documents/file';
import { createDocumentAndUpload, FileCommandError } from '@/services/file-commands';
import type { PickedFile } from '@/services/picked-file';

export class DocumentsRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`documents request failed: ${status}`);
    this.name = 'DocumentsRequestError';
    this.status = status;
    this.code = code;
  }
}

export type DocumentDraft = {
  title: string;
  type: CreateDocumentRequestType;
  visibility: CreateDocumentRequestVisibility;
  expiresOn: string;
};

function errorCode(data: unknown): string | undefined {
  if (typeof data !== 'object' || data === null || !('error' in data)) {
    return undefined;
  }
  const error = data.error;
  if (typeof error !== 'object' || error === null || !('code' in error)) {
    return undefined;
  }
  return typeof error.code === 'string' ? error.code : undefined;
}

export async function fetchDocuments(apartmentId: string): Promise<Document[]> {
  const result = await listDocuments(apartmentId);
  if (result.status !== 200) {
    throw new DocumentsRequestError(result.status, errorCode(result.data));
  }
  return result.data.documents;
}

async function waitForDocument(apartmentId: string, documentId: string): Promise<Document> {
  const deadline = Date.now() + 15_000;
  while (Date.now() < deadline) {
    const documents = await fetchDocuments(apartmentId);
    // Inbox writes object.committed after completion. The list stays without
    // the new row until the same id is available.
    const found = documents.find(
      (document) => document.id === documentId && document.status === 'available',
    );
    if (found) {
      return found;
    }
    await new Promise((resolve) => {
      setTimeout(resolve, 300);
    });
  }
  throw new DocumentsRequestError(404, 'awaiting_upload');
}

export async function saveApartmentDocument(
  apartmentId: string,
  draft: DocumentDraft,
  file: PickedFile,
): Promise<Document> {
  const refusal = documentFileRefusal(file);
  if (refusal === 'too_large') {
    throw new DocumentsRequestError(400, 'too_large');
  }
  if (refusal === 'unsupported_type') {
    throw new DocumentsRequestError(400, 'unsupported_type');
  }
  const expiresOn = draft.expiresOn.trim();
  try {
    const started = await createDocumentAndUpload(
      apartmentId,
      {
        title: draft.title.trim(),
        type: draft.type,
        visibility: draft.visibility,
        ...(expiresOn === '' ? {} : { expires_on: expiresOn }),
      },
      file,
    );
    // Bytes must land and completion must succeed before the document is saved.
    return waitForDocument(apartmentId, started.document.id);
  } catch (error) {
    if (error instanceof DocumentsRequestError) {
      throw error;
    }
    if (error instanceof FileCommandError) {
      throw new DocumentsRequestError(error.status);
    }
    throw error;
  }
}

export async function removeApartmentDocument(
  apartmentId: string,
  documentId: string,
): Promise<void> {
  const result = await deleteDocument(apartmentId, documentId);
  if (result.status !== 204) {
    throw new DocumentsRequestError(result.status, errorCode(result.data));
  }
}
