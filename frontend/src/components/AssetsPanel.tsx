import { Browser } from "@wailsio/runtime";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Asset, Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import { Update as UpdateAsset } from "../../bindings/my-invests/internal/asset/service";
import { ImportResult as GPWImportResult } from "../../bindings/my-invests/internal/gpw/models";
import { ImportSessionFile } from "../../bindings/my-invests/internal/gpw/service";
import { Price } from "../../bindings/my-invests/internal/price/models";
import { Set as SetPrice } from "../../bindings/my-invests/internal/price/service";
import { formatAmount } from "../format";
import { translateError } from "../i18n";
import { marketListId } from "./MarketSuggestions";

const assetKinds = Object.values(AssetKind).filter((k) => k !== AssetKind.$zero);
const gpwArchiveUrl = "https://www.gpw.pl/archiwum-notowan";

function today(): string {
  const now = new Date();
  now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
  return now.toISOString().slice(0, 10);
}

type Props = {
  assets: Asset[];
  prices: Map<number, Price>;
  heldAssetIds: Set<number>;
  onChanged: () => void;
};

export function AssetsPanel({ assets, prices, heldAssetIds, onChanged }: Props) {
  const { t } = useTranslation();
  const [onlyHeld, setOnlyHeld] = useState(true);
  const [gpwResult, setGpwResult] = useState<GPWImportResult | null>(null);
  const [gpwError, setGpwError] = useState<string | null>(null);
  const [importing, setImporting] = useState(false);
  const shown = assets.filter((a) => !onlyHeld || heldAssetIds.has(a.id));

  const importGPW = async () => {
    setImporting(true);
    setGpwError(null);
    try {
      const result = await ImportSessionFile();
      if (result.instruments > 0) {
        setGpwResult(result);
        onChanged();
      }
    } catch (err) {
      setGpwError(translateError(t, err));
    } finally {
      setImporting(false);
    }
  };

  const updated = gpwResult?.updated ?? [];
  const missing = gpwResult?.missing ?? [];
  const mismatched = gpwResult?.currencyMismatch ?? [];

  return (
    <div className="stack">
      <section className="panel stack">
        <div className="toolbar">
          <div>
            <h3>{t("assets.gpwTitle")}</h3>
            <p className="muted small">
              {t("assets.gpwHint")}{" "}
              <button type="button" className="link small" onClick={() => Browser.OpenURL(gpwArchiveUrl)}>
                {t("assets.gpwOpenArchive")}
              </button>
            </p>
          </div>
          <button type="button" onClick={importGPW} disabled={importing}>
            {t("assets.gpwImport")}
          </button>
        </div>
        {gpwError && (
          <p className="error" role="alert">
            {gpwError}
          </p>
        )}
        {gpwResult && (
          <div className="small">
            <p>
              {t("assets.gpwUpdated", { count: updated.length, instruments: gpwResult.instruments })}
              {updated.length > 0 && ` (${updated.map((u) => `${u.symbol} ${u.price}`).join(", ")})`}
            </p>
            {gpwResult.onlyIndices && <p className="error">{t("assets.gpwOnlyIndices")}</p>}
            {missing.length > 0 && !gpwResult.onlyIndices && (
              <p className="muted">{t("assets.gpwMissing", { symbols: missing.join(", ") })}</p>
            )}
            {mismatched.length > 0 && (
              <p className="muted">{t("assets.gpwCurrencyMismatch", { symbols: mismatched.join(", ") })}</p>
            )}
          </div>
        )}
      </section>

      <div className="toolbar">
        <label className="checkbox">
          <input type="checkbox" checked={onlyHeld} onChange={(e) => setOnlyHeld(e.target.checked)} />
          {t("assets.onlyHeld")}
        </label>
        <span className="muted small">{t("assets.manualHint")}</span>
      </div>

      <section className="panel flush">
        {shown.length === 0 ? (
          <p className="muted padded">{t("assets.empty")}</p>
        ) : (
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>{t("import.symbol")}</th>
                  <th>{t("import.assetName")}</th>
                  <th>{t("import.assetKind")}</th>
                  <th>{t("assets.market")}</th>
                  <th title={t("assets.quoteSymbolHint")}>{t("assets.quoteSymbol")}</th>
                  <th className="number">{t("assets.lastPrice")}</th>
                  <th>{t("assets.priceDate")}</th>
                  <th>{t("assets.newPrice")}</th>
                </tr>
              </thead>
              <tbody>
                {shown.map((a) => (
                  <AssetRow key={a.id} asset={a} price={prices.get(a.id)} onSaved={onChanged} />
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}

function AssetRow({ asset, price, onSaved }: { asset: Asset; price: Price | undefined; onSaved: () => void }) {
  const { t } = useTranslation();
  const [date, setDate] = useState(today());
  const [value, setValue] = useState("");
  const [kind, setKind] = useState<AssetKind>(asset.kind);
  const [market, setMarket] = useState(asset.market);
  const [quoteSymbol, setQuoteSymbol] = useState(asset.quoteSymbol);
  const [error, setError] = useState<string | null>(null);
  const classificationChanged =
    kind !== asset.kind || market.trim() !== asset.market || quoteSymbol.trim() !== asset.quoteSymbol;

  const saveClassification = async () => {
    try {
      await UpdateAsset(asset.id, kind, market, quoteSymbol);
      setError(null);
      onSaved();
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  const save = async () => {
    try {
      await SetPrice(asset.id, date, value);
      setValue("");
      setError(null);
      onSaved();
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  return (
    <tr>
      <td className="nowrap">{asset.symbol}</td>
      <td>{asset.name !== asset.symbol && asset.name}</td>
      <td>
        <select value={kind} onChange={(e) => setKind(e.target.value as AssetKind)} aria-label={t("import.assetKind")}>
          {assetKinds.map((k) => (
            <option key={k} value={k}>
              {t(`assetKind.${k}`)}
            </option>
          ))}
        </select>
      </td>
      <td>
        <input
          className="narrow-input"
          list={marketListId}
          value={market}
          onChange={(e) => setMarket(e.target.value)}
          aria-label={t("assets.market")}
        />
      </td>
      <td>
        <div className="price-form">
          <input
            className="narrow-input"
            value={quoteSymbol}
            onChange={(e) => setQuoteSymbol(e.target.value)}
            placeholder={asset.name}
            aria-label={t("assets.quoteSymbol")}
          />
          {classificationChanged && (
            <button type="button" onClick={saveClassification}>
              {t("operationForm.save")}
            </button>
          )}
        </div>
      </td>
      <td className="number nowrap">{price ? formatAmount(price.price, price.currency) : "—"}</td>
      <td className="nowrap">{price?.date}</td>
      <td>
        <form
          className="price-form"
          onSubmit={(e) => {
            e.preventDefault();
            save();
          }}
        >
          <input type="date" value={date} onChange={(e) => setDate(e.target.value)} aria-label={t("assets.priceDate")} />
          <input
            inputMode="decimal"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            placeholder={asset.currency}
            aria-label={t("assets.newPrice")}
          />
          <button type="submit" disabled={value.trim() === ""}>
            {t("operationForm.save")}
          </button>
        </form>
        {error && (
          <div className="error small" role="alert">
            {error}
          </div>
        )}
      </td>
    </tr>
  );
}
