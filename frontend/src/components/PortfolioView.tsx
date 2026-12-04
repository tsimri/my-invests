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
import { translateError } from "../i18n";
import { AccountsPanel } from "./AccountsPanel";
import { HoldingsPanel } from "./HoldingsPanel";
import { MyfundImport } from "./MyfundImport";
import { OperationForm } from "./OperationForm";
import { OperationsTable } from "./OperationsTable";
import { Section } from "./Sidebar";

// null: the form is closed; { newType }: adding; an Operation: editing it.
type FormState = null | { newType: Type } | Operation;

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
  const [form, setForm] = useState<FormState>(null);
  const [error, setError] = useState<string | null>(null);

  const reload = () =>
    Promise.all([ListAccounts(portfolio.id), ListAssets(), ListOperations(portfolio.id), LoadSummary(portfolio.id)])
      .then(([accountList, assetList, operationList, loadedSummary]) => {
        setAccounts(accountList ?? []);
        setAssets(assetList ?? []);
        setOperations(operationList ?? []);
        setSummary(loadedSummary);
      })
      .catch((err) => setError(translateError(t, err)));

  useEffect(() => {
    setForm(null);
    reload();
  }, [portfolio.id]);

  useEffect(() => {
    if (requestedOperation) setForm({ newType: requestedOperation.type });
  }, [requestedOperation]);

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

      {section === "holdings" && summary && <HoldingsPanel summary={summary} />}

      {section === "operations" &&
        (form !== null ? (
          <OperationForm
            key={"newType" in form ? `new-${form.newType}` : form.id}
            accounts={accounts}
            assets={assets}
            operation={"newType" in form ? null : form}
            initialType={"newType" in form ? form.newType : form.type}
            onSaved={() => {
              setForm(null);
              reload();
            }}
            onCancel={() => setForm(null)}
          />
        ) : accounts.length === 0 ? (
          <p className="muted">{t("operations.needAccount")}</p>
        ) : (
          <OperationsTable
            operations={operations}
            onAdd={() => setForm({ newType: Type.TypeBuy })}
            onEdit={setForm}
            onDelete={deleteOperation}
          />
        ))}

      {section === "accounts" && (
        <AccountsPanel
          portfolioId={portfolio.id}
          accounts={accounts}
          cashByAccount={new Map((summary?.accounts ?? []).map((a) => [a.accountId, a.cash ?? []]))}
          onChanged={reload}
        />
      )}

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
