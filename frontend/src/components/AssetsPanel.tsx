import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Asset, Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import { Update as UpdateAsset } from "../../bindings/my-invests/internal/asset/service";
import { Price } from "../../bindings/my-invests/internal/price/models";
import { Set as SetPrice } from "../../bindings/my-invests/internal/price/service";
import { formatAmount } from "../format";
import { translateError } from "../i18n";
import { marketListId } from "./MarketSuggestions";

const assetKinds = Object.values(AssetKind).filter((k) => k !== AssetKind.$zero);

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
  const shown = assets.filter((a) => !onlyHeld || heldAssetIds.has(a.id));

  return (
    <div className="stack">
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
  const [error, setError] = useState<string | null>(null);
  const classificationChanged = kind !== asset.kind || market.trim() !== asset.market;

  const saveClassification = async () => {
    try {
      await UpdateAsset(asset.id, kind, market);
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
        <div className="price-form">
          <input
            list={marketListId}
            value={market}
            onChange={(e) => setMarket(e.target.value)}
            aria-label={t("assets.market")}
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
