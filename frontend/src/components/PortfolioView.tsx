import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account } from "../../bindings/my-invests/internal/account/models";
import { List as ListAccounts } from "../../bindings/my-invests/internal/account/service";
import { Operation } from "../../bindings/my-invests/internal/operation/models";
import { List as ListOperations } from "../../bindings/my-invests/internal/operation/service";
import { Portfolio } from "../../bindings/my-invests/internal/portfolio/models";
import { translateError } from "../i18n";
import { AccountsPanel } from "./AccountsPanel";
import { MyfundImport } from "./MyfundImport";
import { OperationsTable } from "./OperationsTable";

export function PortfolioView({ portfolio }: { portfolio: Portfolio }) {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [operations, setOperations] = useState<Operation[]>([]);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const reload = () =>
    Promise.all([ListAccounts(portfolio.id), ListOperations(portfolio.id)])
      .then(([accountList, operationList]) => {
        setAccounts(accountList ?? []);
        setOperations(operationList ?? []);
      })
      .catch((err) => setError(translateError(t, err)));

  useEffect(() => {
    setImporting(false);
    reload();
  }, [portfolio.id]);

  if (importing) {
    return (
      <MyfundImport
        portfolioId={portfolio.id}
        accounts={accounts}
        onClose={() => {
          setImporting(false);
          reload();
        }}
      />
    );
  }

  return (
    <div className="stack">
      <header className="view-header">
        <h2>{portfolio.name}</h2>
        <button type="button" onClick={() => setImporting(true)}>
          {t("import.start")}
        </button>
      </header>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <AccountsPanel portfolioId={portfolio.id} accounts={accounts} onChanged={reload} />
      <OperationsTable operations={operations} />
    </div>
  );
}
