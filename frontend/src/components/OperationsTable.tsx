import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Operation } from "../../bindings/my-invests/internal/operation/models";
import { formatAmount, formatExecutedAt, formatQuantity } from "../format";

type Props = {
  operations: Operation[];
  onAdd: () => void;
  onEdit: (operation: Operation) => void;
  onDelete: (operation: Operation) => void;
};

export function OperationsTable({ operations, onAdd, onEdit, onDelete }: Props) {
  const { t } = useTranslation();
  // Deleting asks for a second click instead of window.confirm, which the webview may not show.
  const [confirmingId, setConfirmingId] = useState<number | null>(null);

  return (
    <section className="panel">
      <header className="panel-header">
        <h2>{t("operations.title")}</h2>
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
                  <td className="nowrap row-actions">
                    <button type="button" className="link" onClick={() => onEdit(o)}>
                      {t("operations.edit")}
                    </button>
                    {confirmingId === o.id ? (
                      <button type="button" className="link danger" onClick={() => onDelete(o)} onBlur={() => setConfirmingId(null)}>
                        {t("operations.confirmDelete")}
                      </button>
                    ) : (
                      <button type="button" className="link" onClick={() => setConfirmingId(o.id)}>
                        {t("operations.delete")}
                      </button>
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
