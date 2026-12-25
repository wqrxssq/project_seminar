import { ObjectTransferError } from '@/services/object-upload';
import { isDocumentContentType, maxFileBytes, type PickedFile } from '@/services/picked-file';

export type DocumentFileRefusal = 'too_large' | 'unsupported_type';

export function documentFileRefusal(file: PickedFile): DocumentFileRefusal | null {
  if (file.byteSize > maxFileBytes) {
    return 'too_large';
  }
  if (!isDocumentContentType(file.contentType)) {
    return 'unsupported_type';
  }
  return null;
}

export function documentFileRefusalFromUnknown(error: unknown): DocumentFileRefusal | null {
  if (error instanceof ObjectTransferError && error.code === 'rejected') {
    return refusalFromReason(error.rejectReason);
  }
  return null;
}

function refusalFromReason(reason: string | undefined): DocumentFileRefusal {
  const text = (reason ?? '').toLowerCase();
  if (text.includes('20 mb') || text.includes('larger')) {
    return 'too_large';
  }
  return 'unsupported_type';
}
