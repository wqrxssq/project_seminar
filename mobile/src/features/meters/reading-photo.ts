import { ObjectTransferError } from '@/services/object-upload';
import { isPhotoContentType, maxFileBytes, type PickedFile } from '@/services/picked-file';

export type ReadingPhotoRefusal = 'pdf' | 'too_large' | 'unsupported_type';

export function readingPhotoRefusal(file: PickedFile): ReadingPhotoRefusal | null {
  if (file.byteSize > maxFileBytes) {
    return 'too_large';
  }
  if (file.contentType === 'application/pdf') {
    return 'pdf';
  }
  if (!isPhotoContentType(file.contentType)) {
    return 'unsupported_type';
  }
  return null;
}

export function readingPhotoRefusalFromUnknown(error: unknown): ReadingPhotoRefusal | null {
  if (error instanceof ObjectTransferError && error.code === 'rejected') {
    return refusalFromReason(error.rejectReason);
  }
  return null;
}

function refusalFromReason(reason: string | undefined): ReadingPhotoRefusal {
  const text = (reason ?? '').toLowerCase();
  if (text.includes('20 mb') || text.includes('larger')) {
    return 'too_large';
  }
  if (text.includes('pdf') || text.includes('jpeg or png')) {
    return 'pdf';
  }
  return 'unsupported_type';
}
