import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Operation } from "../../bindings/my-invests/internal/operation/models";
import { formatAmount, formatExecutedAt, formatQuantity } from "../format";
import { IconButton } from "./Icon";

export type OperationFilter = { label: string; assetId?: number; accountId?: number; cashOnly?: boolean };

function matches(o: Operation, filter: OperationFilter | null): boolean {
  if (!filter) return true;
  if (filter.cashOnly && o.assetId !== 0) return false;
  if (filter.assetId !== undefined && o.assetId !== filter.assetId) return false;
  return filter.accountId === undefined || o.accountId === filter.accountId;
}

type Props = {
  operations: Operation[];
  filter: OperationFilter | null;
  onClearFilter: () => void;
  onBack?: () => void;
  onAdd: () => void;
  onEdit: (operation: Operation) => void;
  onDelete: (operation: Operation) => void;
};

export function OperationsTable({ operations: all, filter, onClearFilter, onBack, onAdd, onEdit, onDelete }: Props) {
  const { t } = useTranslation();
  // Deleting asks for a second click instead of window.confirm, which the webview may not show.
  const [confirmingId, setConfirmingId] = useState<number | null>(null);
  const operations = all.filter((o) => matches(o, filter));

  return (
    <section className="panel">
      <header className="panel-header">
        <div className="filter-bar">
          {onBack && (
            <button type="button" className="secondary" onClick={onBack}>
              ← {t("operations.backToHoldings")}
            </button>
          )}
          {filter && (
            <div className="filter-chip">
              {t("operations.filteredBy")}: <strong>{filter.label}</strong>
              <button type="button" className="link" onClick={onClearFilter} aria-label={t("operations.clearFilter")}>
                ×
              </button>
            </div>
          )}
        </div>
        <div className="actions">
          <span className="muted">{t("operations.count", { count: operations.length })}</span>
          <button type="button" onClick={onAdd}>
            {t("operations.add")}
          </button>
        </div>
      </header>

      {operations.length === 0 ? (
        <p className="muted">{t("operations.empty")}</p>
      ) : (
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>{t("operations.date")}</th>
                <th>{t("operations.type")}</th>
                <th>{t("operations.account")}</th>
                <th>{t("operations.asset")}</th>
                <th className="number">{t("operations.quantity")}</th>
                <th className="number">{t("operations.price")}</th>
                <th className="number">{t("operations.cash")}</th>
                <th>{t("operations.comment")}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {operations.map((o) => (
                <tr key={o.id}>
                  <td className="nowrap">{formatExecutedAt(o.executedAt)}</td>
                  <td>{t(`operationType.${o.type}`)}</td>
                  <td>{o.accountName}</td>
                  <td title={o.assetName}>{o.assetSymbol}</td>
                  <td className="number">{o.assetSymbol && formatQuantity(o.quantity)}</td>
                  <td className="number nowrap">{o.assetSymbol && formatAmount(o.price, o.priceCurrency)}</td>
                  <td className="number nowrap">{formatAmount(o.cashAmount, o.cashCurrency)}</td>
                  <td className="muted">{o.comment}</td>
                  <td className="nowrap row-actions icon-actions">
                    <IconButton icon="edit" label={t("operations.edit")} onClick={() => onEdit(o)} />
                    {confirmingId === o.id ? (
                      <button type="button" className="link danger small" onClick={() => onDelete(o)} onBlur={() => setConfirmingId(null)}>
                        {t("operations.confirmDelete")}
                      </button>
                    ) : (
                      <IconButton icon="delete" tone="danger" label={t("operations.delete")} onClick={() => setConfirmingId(o.id)} />
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
