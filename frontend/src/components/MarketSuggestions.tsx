// Common exchanges offered as suggestions; the market field accepts any text.
const markets = ["GPW", "NewConnect", "NASDAQ", "NYSE", "Amsterdam", "Xetra", "Paris", "LSE", "Milan"];

export const marketListId = "market-suggestions";

export function MarketSuggestions() {
  return (
    <datalist id={marketListId}>
      {markets.map((m) => (
        <option key={m} value={m} />
      ))}
    </datalist>
  );
}
