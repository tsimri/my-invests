import { FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account } from "../../bindings/my-invests/internal/account/models";
import { Asset, Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import { Create as CreateAsset } from "../../bindings/my-invests/internal/asset/service";
import { Operation, Type } from "../../bindings/my-invests/internal/operation/models";
import { Create, Update } from "../../bindings/my-invests/internal/operation/service";
import { translateError } from "../i18n";
import { marketListId } from "./MarketSuggestions";

const operationTypes = [Type.TypeBuy, Type.TypeSell, Type.TypeDividend, Type.TypeDeposit, Type.TypeWithdrawal];
const assetKinds = Object.values(AssetKind).filter((k) => k !== AssetKind.$zero);
const baseCurrency = "PLN";
const newAssetOption = -1;

function hasAsset(type: Type): boolean {
  return type === Type.TypeBuy || type === Type.TypeSell || type === Type.TypeDividend;
}

function nowLocal(): string {
  const now = new Date();
  now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
  return now.toISOString().slice(0, 16);
}

function parse(value: string): number {
  return Number(value.replace(",", ".")) || 0;
}

// Cash moved by a trade when price and cash share a currency; with different
// currencies the exchange rate is unknown, so the user enters the amount.
function suggestedAmount(type: Type, quantity: string, price: string, fee: string, tax: string): string {
  const gross = parse(quantity) * parse(price);
  const costs = parse(fee) + parse(tax);
  const amount = type === Type.TypeBuy ? gross + costs : gross - costs;
  return amount > 0 ? amount.toFixed(2) : "";
}

// Values for a new operation started from a holding, e.g. "sell this position".
export type OperationPreset = { accountId?: number; assetId?: number; price?: string };

type Props = {
  accounts: Account[];
  assets: Asset[];
  operation: Operation | null;
  initialType: Type;
  preset?: OperationPreset;
  onSaved: () => void;
  onCancel: () => void;
};

export function OperationForm({ accounts, assets, operation, initialType, preset, onSaved, onCancel }: Props) {
  const { t } = useTranslation();
  const [type, setType] = useState<Type>(initialType);
  const [accountId, setAccountId] = useState(operation?.accountId ?? preset?.accountId ?? accounts[0]?.id ?? 0);
  const [executedAt, setExecutedAt] = useState(operation?.executedAt ?? nowLocal());
  const [assetId, setAssetId] = useState(operation?.assetId || preset?.assetId || assets[0]?.id || newAssetOption);
  const [quantity, setQuantity] = useState(operation?.quantity ?? "");
  const [price, setPrice] = useState(operation?.price ?? preset?.price ?? "");
  const [fee, setFee] = useState(operation?.fee ?? "");
  const [tax, setTax] = useState(operation?.tax ?? "");
  const [amount, setAmount] = useState(operation ? operation.cashAmount.replace("-", "") : "");
  const [amountEdited, setAmountEdited] = useState(operation !== null);
  const [cashCurrency, setCashCurrency] = useState(operation?.cashCurrency ?? baseCurrency);
  const [comment, setComment] = useState(operation?.comment ?? "");
  const [newAsset, setNewAsset] = useState({ kind: AssetKind.KindStock, name: "", symbol: "", currency: baseCurrency, market: "" });
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const withAsset = hasAsset(type);
  const selectedAsset = assets.find((a) => a.id === assetId);
  const priceCurrency = assetId === newAssetOption ? newAsset.currency : (selectedAsset?.currency ?? baseCurrency);
  const canSuggest = withAsset && priceCurrency.toUpperCase() === cashCurrency.toUpperCase();
  const shownAmount = canSuggest && !amountEdited ? suggestedAmount(type, quantity, price, fee, tax) : amount;

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      let chosenAssetId = withAsset ? assetId : 0;
      if (withAsset && assetId === newAssetOption) {
        const created = await CreateAsset(newAsset.kind, newAsset.name, newAsset.symbol, newAsset.currency, newAsset.market);
        chosenAssetId = created.id;
        setAssetId(created.id);
      }
      const input = {
        accountId,
        assetId: chosenAssetId,
        type,
        executedAt,
        quantity: withAsset ? quantity : "",
        price: withAsset ? price : "",
        priceCurrency: withAsset ? priceCurrency : "",
        amount: shownAmount,
        cashCurrency,
        fee,
        tax,
        comment,
      };
      if (operation) {
        await Update(operation.id, input);
      } else {
        await Create(input);
      }
      onSaved();
    } catch (err) {
      setError(translateError(t, err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form className="panel stack" onSubmit={handleSubmit}>
      <h3>{operation ? t("operationForm.editTitle") : t("operationForm.addTitle")}</h3>

      <div className="form-grid">
        <label>
          {t("operations.type")}
          <select value={type} onChange={(e) => setType(e.target.value as Type)}>
            {operationTypes.map((ot) => (
              <option key={ot} value={ot}>
                {t(`operationType.${ot}`)}
              </option>
            ))}
          </select>
        </label>
        <label>
          {t("operations.account")}
          <select value={accountId} onChange={(e) => setAccountId(Number(e.target.value))}>
            {accounts.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          {t("operations.date")}
          <input type="datetime-local" value={executedAt} onChange={(e) => setExecutedAt(e.target.value)} required />
        </label>

        {withAsset && (
          <label>
            {t("operations.asset")}
            <select value={assetId} onChange={(e) => setAssetId(Number(e.target.value))}>
              {assets.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.symbol === a.name ? a.name : `${a.symbol} — ${a.name}`}
                </option>
              ))}
              <option value={newAssetOption}>{t("operationForm.newAsset")}</option>
            </select>
          </label>
        )}
      </div>

      {withAsset && assetId === newAssetOption && (
        <div className="form-grid nested">
          <label>
            {t("import.assetKind")}
            <select value={newAsset.kind} onChange={(e) => setNewAsset({ ...newAsset, kind: e.target.value as AssetKind })}>
              {assetKinds.map((k) => (
                <option key={k} value={k}>
                  {t(`assetKind.${k}`)}
                </option>
              ))}
            </select>
          </label>
          <label>
            {t("import.symbol")}
            <input value={newAsset.symbol} onChange={(e) => setNewAsset({ ...newAsset, symbol: e.target.value })} />
          </label>
          <label>
            {t("import.assetName")}
            <input value={newAsset.name} onChange={(e) => setNewAsset({ ...newAsset, name: e.target.value })} />
          </label>
          <label>
            {t("import.currency")}
            <input
              value={newAsset.currency}
              maxLength={3}
              onChange={(e) => setNewAsset({ ...newAsset, currency: e.target.value.toUpperCase() })}
            />
          </label>
          <label>
            {t("assets.market")}
            <input
              list={marketListId}
              value={newAsset.market}
              onChange={(e) => setNewAsset({ ...newAsset, market: e.target.value })}
              placeholder={t("assets.marketPlaceholder")}
            />
          </label>
        </div>
      )}

      <div className="form-grid">
        {withAsset && (
          <>
            <label>
              {type === Type.TypeDividend ? t("operationForm.sharesHeld") : t("operations.quantity")}
              <input inputMode="decimal" value={quantity} onChange={(e) => setQuantity(e.target.value)} />
            </label>
            <label>
              {type === Type.TypeDividend ? t("operationForm.dividendPerShare") : t("operations.price")} ({priceCurrency})
              <input inputMode="decimal" value={price} onChange={(e) => setPrice(e.target.value)} />
            </label>
            <label>
              {t("operationForm.fee")}
              <input inputMode="decimal" value={fee} onChange={(e) => setFee(e.target.value)} />
            </label>
          </>
        )}
        <label>
          {t("operationForm.tax")}
          <input inputMode="decimal" value={tax} onChange={(e) => setTax(e.target.value)} />
        </label>
        <label>
          {t("operationForm.amount")}
          <input
            inputMode="decimal"
            value={shownAmount}
            onChange={(e) => {
              setAmount(e.target.value);
              setAmountEdited(true);
            }}
            required
          />
        </label>
        <label>
          {t("operationForm.cashCurrency")}
          <input value={cashCurrency} maxLength={3} onChange={(e) => setCashCurrency(e.target.value.toUpperCase())} />
        </label>
      </div>
      <p className="muted small">
        {canSuggest ? t("operationForm.amountHint") : withAsset ? t("operationForm.amountForeignHint") : t("operationForm.amountCashHint")}
      </p>

      <label>
        {t("operations.comment")}
        <input value={comment} onChange={(e) => setComment(e.target.value)} />
      </label>

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <div className="actions">
        <button type="button" className="secondary" onClick={onCancel} disabled={busy}>
          {t("import.cancel")}
        </button>
        <button type="submit" disabled={busy}>
          {t("operationForm.save")}
        </button>
      </div>
    </form>
  );
}
