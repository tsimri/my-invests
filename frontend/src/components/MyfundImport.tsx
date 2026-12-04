import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Account, Kind as AccountKind } from "../../bindings/my-invests/internal/account/models";
import { Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import {
  AccountChoice,
  AccountPlan,
  AccountSource,
  AssetPlan,
  ImportResult,
  OperationPlan,
  SkippedRow,
} from "../../bindings/my-invests/internal/myfund/models";
import { ChooseFile, Import, Preview } from "../../bindings/my-invests/internal/myfund/service";
import { formatAmount, formatExecutedAt } from "../format";
import { translateError } from "../i18n";
import { accountKinds } from "./AccountsPanel";
import { marketListId } from "./MarketSuggestions";

const assetKinds = Object.values(AssetKind).filter((k) => k !== AssetKind.$zero);

// Operations whose account the importer could only guess; the user confirms them.
const guessedSources = [AccountSource.AccountFromComment, AccountSource.AccountFromNearestTrade, AccountSource.AccountSourceUnavailable];

// Go returns empty slices as null over the bridge; normalize once after loading.
type LoadedPreview = {
  accounts: AccountPlan[];
  assets: AssetPlan[];
  operations: OperationPlan[];
  skipped: SkippedRow[];
};

type Props = {
  portfolioId: number;
  accounts: Account[];
  onClose: () => void;
};

export function MyfundImport({ portfolioId, accounts, onClose }: Props) {
  const { t } = useTranslation();
  const [path, setPath] = useState("");
  const [preview, setPreview] = useState<LoadedPreview | null>(null);
  const [accountChoices, setAccountChoices] = useState<Record<string, AccountChoice>>({});
  const [assetKindChoices, setAssetKindChoices] = useState<Record<string, AssetKind>>({});
  const [assetMarketChoices, setAssetMarketChoices] = useState<Record<string, string>>({});
  const [assignments, setAssignments] = useState<Record<string, string>>({});
  const [result, setResult] = useState<ImportResult | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (err) {
      setError(translateError(t, err));
    } finally {
      setBusy(false);
    }
  };

  const chooseFile = () =>
    run(async () => {
      const chosen = await ChooseFile();
      if (!chosen) return;
      const response = await Preview(chosen, portfolioId);
      const loaded: LoadedPreview = {
        accounts: response.accounts ?? [],
        assets: response.assets ?? [],
        operations: response.operations ?? [],
        skipped: response.skipped ?? [],
      };
      setPath(chosen);
      setPreview(loaded);
      setResult(null);
      setAccountChoices(
        Object.fromEntries(
          loaded.accounts.map((a) => [
            a.myfundName,
            { myfundName: a.myfundName, existingAccountId: a.existingAccountId, name: a.myfundName, kind: a.kind },
          ]),
        ),
      );
      setAssetKindChoices(Object.fromEntries(loaded.assets.map((a) => [a.myfundName, a.kind])));
      setAssetMarketChoices(Object.fromEntries(loaded.assets.map((a) => [a.myfundName, a.market])));
      setAssignments(Object.fromEntries(loaded.operations.map((o) => [o.key, o.myfundAccount])));
    });

  const startImport = () =>
    run(async () => {
      const imported = await Import({
        path,
        portfolioId,
        accounts: Object.values(accountChoices),
        assetKinds: assetKindChoices,
        assetMarkets: assetMarketChoices,
        assignments,
      });
      setResult(imported);
      setPreview(null);
    });

  const updateAccountChoice = (myfundName: string, change: Partial<AccountChoice>) =>
    setAccountChoices((prev) => ({ ...prev, [myfundName]: { ...prev[myfundName], ...change } }));

  if (result) {
    return (
      <section className="panel stack">
        <h2>{t("import.title")}</h2>
        <p>{t("import.done", { ...result })}</p>
        <div>
          <button type="button" onClick={onClose}>
            {t("import.back")}
          </button>
        </div>
      </section>
    );
  }

  const pending = preview?.operations.filter((o) => !o.alreadyImported) ?? [];
  const toConfirm = pending.filter((o) => guessedSources.includes(o.accountSource));
  const newAssets = preview?.assets.filter((a) => a.existingAssetId === 0) ?? [];
  const hasUnassigned = toConfirm.some((o) => !assignments[o.key]);

  return (
    <div className="stack">
      <header className="view-header">
        <p className="muted">{t("import.hint")}</p>
        <div className="actions">
          <button type="button" className="secondary" onClick={onClose} disabled={busy}>
            {t("import.cancel")}
          </button>
          <button type="button" onClick={chooseFile} disabled={busy}>
            {t("import.chooseFile")}
          </button>
        </div>
      </header>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {preview && (
        <>
          <section className="panel">
            <p className="nowrap-ellipsis" title={path}>
              {path}
            </p>
            <p>
              {t("import.summary", {
                pending: pending.length,
                alreadyImported: preview.operations.length - pending.length,
                skipped: preview.skipped.length,
              })}
            </p>
          </section>

          <section className="panel">
            <h3>{t("import.accounts")}</h3>
            <p className="muted">{t("import.accountsHint")}</p>
            <table>
              <thead>
                <tr>
                  <th>{t("import.myfundAccount")}</th>
                  <th>{t("import.target")}</th>
                  <th>{t("import.newAccountName")}</th>
                  <th>{t("accounts.kind")}</th>
                </tr>
              </thead>
              <tbody>
                {preview.accounts.map((a) => {
                  const choice = accountChoices[a.myfundName];
                  const creating = choice.existingAccountId === 0;
                  return (
                    <tr key={a.myfundName}>
                      <td>{a.myfundName}</td>
                      <td>
                        <select
                          value={choice.existingAccountId}
                          onChange={(e) => updateAccountChoice(a.myfundName, { existingAccountId: Number(e.target.value) })}
                        >
                          <option value={0}>{t("import.createAccount")}</option>
                          {accounts.map((existing) => (
                            <option key={existing.id} value={existing.id}>
                              {existing.name}
                            </option>
                          ))}
                        </select>
                      </td>
                      <td>
                        {creating && (
                          <input
                            value={choice.name}
                            onChange={(e) => updateAccountChoice(a.myfundName, { name: e.target.value })}
                            aria-label={t("import.newAccountName")}
                          />
                        )}
                      </td>
                      <td>
                        {creating && (
                          <select
                            value={choice.kind}
                            onChange={(e) => updateAccountChoice(a.myfundName, { kind: e.target.value as AccountKind })}
                            aria-label={t("accounts.kind")}
                          >
                            {accountKinds.map((k) => (
                              <option key={k} value={k}>
                                {t(`accountKind.${k}`)}
                              </option>
                            ))}
                          </select>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </section>

          {newAssets.length > 0 && (
            <section className="panel">
              <h3>{t("import.assets")}</h3>
              <table>
                <thead>
                  <tr>
                    <th>{t("import.symbol")}</th>
                    <th>{t("import.assetName")}</th>
                    <th>{t("import.currency")}</th>
                    <th>{t("import.assetKind")}</th>
                    <th>{t("assets.market")}</th>
                  </tr>
                </thead>
                <tbody>
                  {newAssets.map((a) => (
                    <tr key={a.myfundName}>
                      <td>{a.symbol}</td>
                      <td>{a.name}</td>
                      <td>{a.currency}</td>
                      <td>
                        <select
                          value={assetKindChoices[a.myfundName]}
                          onChange={(e) =>
                            setAssetKindChoices((prev) => ({ ...prev, [a.myfundName]: e.target.value as AssetKind }))
                          }
                          aria-label={t("import.assetKind")}
                        >
                          {assetKinds.map((k) => (
                            <option key={k} value={k}>
                              {t(`assetKind.${k}`)}
                            </option>
                          ))}
                        </select>
                      </td>
                      <td>
                        <input
                          list={marketListId}
                          value={assetMarketChoices[a.myfundName] ?? ""}
                          onChange={(e) =>
                            setAssetMarketChoices((prev) => ({ ...prev, [a.myfundName]: e.target.value }))
                          }
                          aria-label={t("assets.market")}
                        />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          )}

          {toConfirm.length > 0 && (
            <section className="panel">
              <h3>{t("import.cashOperations")}</h3>
              <p className="muted">{t("import.cashOperationsHint")}</p>
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>{t("operations.date")}</th>
                      <th>{t("operations.type")}</th>
                      <th className="number">{t("operations.cash")}</th>
                      <th>{t("operations.comment")}</th>
                      <th>{t("import.myfundAccount")}</th>
                      <th>{t("import.suggestedBy")}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {toConfirm.map((o) => (
                      <tr key={o.key}>
                        <td className="nowrap">{formatExecutedAt(o.executedAt)}</td>
                        <td>{t(`operationType.${o.type}`)}</td>
                        <td className="number nowrap">{formatAmount(o.cashAmount, o.cashCurrency)}</td>
                        <td className="muted">{o.comment}</td>
                        <td>
                          <select
                            value={assignments[o.key]}
                            onChange={(e) => setAssignments((prev) => ({ ...prev, [o.key]: e.target.value }))}
                            aria-label={t("import.myfundAccount")}
                          >
                            {!assignments[o.key] && <option value="">—</option>}
                            {preview.accounts.map((a) => (
                              <option key={a.myfundName} value={a.myfundName}>
                                {a.myfundName}
                              </option>
                            ))}
                          </select>
                        </td>
                        <td>
                          <span className="badge">{t(`accountSource.${o.accountSource}`)}</span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}

          {preview.skipped.length > 0 && (
            <section className="panel">
              <h3>{t("import.skipped")}</h3>
              <table>
                <thead>
                  <tr>
                    <th className="number">{t("import.line")}</th>
                    <th>{t("operations.type")}</th>
                    <th>{t("operations.asset")}</th>
                    <th className="number">{t("import.value")}</th>
                    <th>{t("import.reason")}</th>
                  </tr>
                </thead>
                <tbody>
                  {preview.skipped.map((s) => (
                    <tr key={s.line}>
                      <td className="number">{s.line}</td>
                      <td>{s.operation}</td>
                      <td>{s.asset}</td>
                      <td className="number nowrap">{formatAmount(s.value)}</td>
                      <td>{t(`skipReason.${s.reason}`)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          )}

          <div className="actions">
            <button type="button" onClick={startImport} disabled={busy || hasUnassigned || pending.length === 0}>
              {t("import.confirm", { count: pending.length })}
            </button>
          </div>
        </>
      )}
    </div>
  );
}
