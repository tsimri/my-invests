import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account } from "../../bindings/my-invests/internal/account/models";
import { List as ListAccounts } from "../../bindings/my-invests/internal/account/service";
import { Asset } from "../../bindings/my-invests/internal/asset/models";
import { List as ListAssets } from "../../bindings/my-invests/internal/asset/service";
import { Summary } from "../../bindings/my-invests/internal/holding/models";
import { Summary as LoadSummary } from "../../bindings/my-invests/internal/holding/service";
import { Operation, Type } from "../../bindings/my-invests/internal/operation/models";
import { Delete as DeleteOperation, List as ListOperations } from "../../bindings/my-invests/internal/operation/service";
import { Portfolio } from "../../bindings/my-invests/internal/portfolio/models";
import { Price } from "../../bindings/my-invests/internal/price/models";
import { Latest as LatestPrices } from "../../bindings/my-invests/internal/price/service";
import { translateError } from "../i18n";
import { AccountsPanel } from "./AccountsPanel";
import { AssetsPanel } from "./AssetsPanel";
import { DataPanel } from "./DataPanel";
import { HoldingAction, HoldingsPanel } from "./HoldingsPanel";
import { MyfundImport } from "./MyfundImport";
import { OperationForm, OperationPreset } from "./OperationForm";
import { OperationFilter, OperationsTable } from "./OperationsTable";
import { Section } from "./Sidebar";

// null: the form is closed; { newType }: adding; an Operation: editing it.
// returnTo brings the user back to where the form was opened from.
type FormState = null | { newType: Type; preset?: OperationPreset; returnTo?: Section } | Operation;

type Props = {
  portfolio: Portfolio;
  section: Section;
  onSectionChange: (section: Section) => void;
  requestedOperation: { type: Type } | null;
};

export function PortfolioView({ portfolio, section, onSectionChange, requestedOperation }: Props) {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [assets, setAssets] = useState<Asset[]>([]);
  const [operations, setOperations] = useState<Operation[]>([]);
  const [summary, setSummary] = useState<Summary | null>(null);
  const [prices, setPrices] = useState<Price[]>([]);
  const [form, setForm] = useState<FormState>(null);
  const [filter, setFilter] = useState<OperationFilter | null>(null);
  const [error, setError] = useState<string | null>(null);

  const reload = () =>
    Promise.all([ListAccounts(portfolio.id), ListAssets(), ListOperations(portfolio.id), LoadSummary(portfolio.id), LatestPrices()])
      .then(([accountList, assetList, operationList, loadedSummary, priceList]) => {
        setAccounts(accountList ?? []);
        setAssets(assetList ?? []);
        setOperations(operationList ?? []);
        setSummary(loadedSummary);
        setPrices(priceList ?? []);
      })
      .catch((err) => setError(translateError(t, err)));

  useEffect(() => {
    setForm(null);
    reload();
  }, [portfolio.id]);

  useEffect(() => {
    if (requestedOperation) setForm({ newType: requestedOperation.type });
  }, [requestedOperation]);

  // A history filter belongs to the visit that opened it; coming back via the menu shows everything.
  useEffect(() => {
    if (section !== "operations") setFilter(null);
  }, [section]);

  const closeForm = () => {
    const returnTo = form !== null && "newType" in form ? form.returnTo : undefined;
    setForm(null);
    if (returnTo) onSectionChange(returnTo);
  };

  const handleHoldingAction = (action: HoldingAction) => {
    switch (action.kind) {
      case "buy":
      case "sell":
        setForm({
          newType: action.kind === "buy" ? Type.TypeBuy : Type.TypeSell,
          preset: { accountId: action.accountId, assetId: action.position.assetId, price: action.position.price },
          returnTo: "holdings",
        });
        break;
      case "history":
        setForm(null);
        setFilter({ label: action.label, assetId: action.position.assetId, accountId: action.accountId });
        break;
      case "deposit":
        setForm({ newType: Type.TypeDeposit, returnTo: "holdings" });
        break;
      case "withdrawal":
        setForm({ newType: Type.TypeWithdrawal, returnTo: "holdings" });
        break;
      case "cashHistory":
        setForm(null);
        setFilter({ label: t("holdings.cashGroup"), cashOnly: true });
        break;
    }
    onSectionChange("operations");
  };

  const deleteOperation = async (operation: Operation) => {
    try {
      await DeleteOperation(operation.id);
      await reload();
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  return (
    <div className="stack">
      <h2 className="section-title">{t(`menu.${section}`)}</h2>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {section === "holdings" && summary && <HoldingsPanel summary={summary} onAction={handleHoldingAction} />}

      {section === "operations" &&
        (form !== null ? (
          <OperationForm
            key={"newType" in form ? `new-${form.newType}-${form.preset?.accountId}-${form.preset?.assetId}` : form.id}
            accounts={accounts}
            assets={assets}
            operation={"newType" in form ? null : form}
            initialType={"newType" in form ? form.newType : form.type}
            preset={"newType" in form ? form.preset : undefined}
            onSaved={() => {
              closeForm();
              reload();
            }}
            onCancel={closeForm}
          />
        ) : accounts.length === 0 ? (
          <p className="muted">{t("operations.needAccount")}</p>
        ) : (
          <OperationsTable
            operations={operations}
            filter={filter}
            onClearFilter={() => setFilter(null)}
            onBack={filter ? () => onSectionChange("holdings") : undefined}
            onAdd={() => setForm({ newType: Type.TypeBuy })}
            onEdit={setForm}
            onDelete={deleteOperation}
          />
        ))}

      {section === "assets" && (
        <AssetsPanel
          assets={assets}
          prices={new Map(prices.map((p) => [p.assetId, p]))}
          heldAssetIds={
            new Set(
              (summary?.accounts ?? []).flatMap((a) =>
                (a.positions ?? []).filter((p) => Number(p.quantity) !== 0).map((p) => p.assetId),
              ),
            )
          }
          onChanged={reload}
        />
      )}

      {section === "accounts" && (
        <AccountsPanel
          portfolioId={portfolio.id}
          accounts={accounts}
          cashByAccount={new Map((summary?.accounts ?? []).map((a) => [a.accountId, a.cash ?? []]))}
          onChanged={reload}
        />
      )}

      {section === "data" && <DataPanel portfolio={portfolio} />}

      {section === "import" && (
        <MyfundImport
          portfolioId={portfolio.id}
          accounts={accounts}
          onClose={() => {
            reload();
            onSectionChange("holdings");
          }}
        />
      )}
    </div>
  );
}
