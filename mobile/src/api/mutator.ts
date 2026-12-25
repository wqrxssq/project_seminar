export type ErrorType<Error> = Error;

export type BodyType<BodyData> = BodyData;

type FetchEnvelope<T> = T extends { data: infer D; status: infer S }
  ? { data: D; status: S; headers: Headers }
  : T;

export async function apiFetch<T>(url: string, options?: RequestInit): Promise<FetchEnvelope<T>> {
  const response = await fetch(url, options);
  const contentType = response.headers.get('content-type') ?? '';
  let data: unknown;
  if (response.status === 204 || response.status === 205) {
    data = undefined;
  } else if (contentType.includes('application/json')) {
    data = await response.json();
  } else {
    data = await response.blob();
  }
  return { data, status: response.status, headers: response.headers } as FetchEnvelope<T>;
}
