export function localIsoDate(now = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export function monthOf(isoDate: string): string {
  return isoDate.slice(0, 7);
}

export function formatReadOn(isoDate: string): string {
  const year = Number(isoDate.slice(0, 4));
  const month = Number(isoDate.slice(5, 7));
  const day = Number(isoDate.slice(8, 10));
  return new Intl.DateTimeFormat('ru-RU').format(new Date(year, month - 1, day));
}

export function formatReadingValue(value: number): string {
  return new Intl.NumberFormat('ru-RU').format(value);
}

export function formatMonth(month: string): string {
  const year = Number(month.slice(0, 4));
  const monthIndex = Number(month.slice(5, 7));
  return new Intl.DateTimeFormat('ru-RU', { month: 'long', year: 'numeric' }).format(
    new Date(year, monthIndex - 1, 1),
  );
}
