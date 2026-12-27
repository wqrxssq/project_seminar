import { confirmPayment, getPayment, submitPayment } from '@/api/generated';
import type { Payment } from '@/api/generated/models';
import { receiptRefusal } from '@/features/payments/receipt';
import { attachReceiptAndUpload, FileCommandError } from '@/services/file-commands';
import { objectIdFromUpload } from '@/services/object-upload';
import type { PickedFile } from '@/services/picked-file';

export class PaymentsRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`payments request failed: ${status}`);
    this.name = 'PaymentsRequestError';
    this.status = status;
    this.code = code;
  }
}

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

export async function fetchPayment(apartmentId: string, month: string): Promise<Payment> {
  const result = await getPayment(apartmentId, month);
  if (result.status !== 200) {
    throw new PaymentsRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

async function waitForReceipt(
  apartmentId: string,
  month: string,
  expectedObjectId: string,
): Promise<Payment> {
  const deadline = Date.now() + 15_000;
  while (Date.now() < deadline) {
    const payment = await fetchPayment(apartmentId, month);
    // Inbox writes object.committed after completion. GET stays on the previous
    // marker until receipt_object_id matches the object just uploaded.
    if (payment.receipt_object_id === expectedObjectId) {
      return payment;
    }
    await new Promise((resolve) => {
      setTimeout(resolve, 300);
    });
  }
  throw new PaymentsRequestError(404, 'awaiting_upload');
}

export async function attachMonthReceipt(
  apartmentId: string,
  month: string,
  file: PickedFile,
): Promise<Payment> {
  const refusal = receiptRefusal(file);
  if (refusal === 'too_large') {
    throw new PaymentsRequestError(400, 'too_large');
  }
  if (refusal === 'unsupported_type') {
    throw new PaymentsRequestError(400, 'unsupported_type');
  }
  try {
    const started = await attachReceiptAndUpload(apartmentId, month, file);
    const upload = started.upload;
    if (!upload) {
      throw new PaymentsRequestError(200, 'awaiting_upload');
    }
    // Bytes must land and completion must succeed before the receipt is saved.
    return waitForReceipt(apartmentId, month, objectIdFromUpload(upload));
  } catch (error) {
    if (error instanceof PaymentsRequestError) {
      throw error;
    }
    if (error instanceof FileCommandError) {
      throw new PaymentsRequestError(error.status);
    }
    throw error;
  }
}

export async function submitMonthPayment(apartmentId: string, month: string): Promise<Payment> {
  const result = await submitPayment(apartmentId, month);
  if (result.status !== 200) {
    throw new PaymentsRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function confirmMonthPayment(apartmentId: string, month: string): Promise<Payment> {
  const result = await confirmPayment(apartmentId, month);
  if (result.status !== 200) {
    throw new PaymentsRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}
