import { useTranslation } from "react-i18next";
import { Operation } from "../../bindings/my-invests/internal/operation/models";
import { formatAmount, formatExecutedAt, formatQuantity } from "../format";

export function OperationsTable({ operations }: { operations: Operation[] }) {
  const { t } = useTranslation();

  return (
    <section className="panel">
      <header className="panel-header">
        <h2>{t("operations.title")}</h2>
        <span className="muted">{t("operations.count", { count: operations.length })}</span>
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
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
