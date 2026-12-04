import i18n from "i18next";

// Decimals arrive as strings to keep them exact in storage; converting to a
// number here is only for display.
export function formatAmount(value: string, currency?: string): string {
  const formatted = new Intl.NumberFormat(i18n.language, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 6,
  }).format(Number(value));
  return currency ? `${formatted} ${currency}` : formatted;
}

export function formatPercent(value: number): string {
  return new Intl.NumberFormat(i18n.language, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(value);
}

export function formatQuantity(value: string): string {
  return new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 8 }).format(Number(value));
}

// Operations store local time as "YYYY-MM-DDTHH:MM"; midnight means the source had no time.
export function formatExecutedAt(value: string): string {
  const [date, time] = value.split("T");
  return time === "00:00" ? date : `${date} ${time}`;
}
