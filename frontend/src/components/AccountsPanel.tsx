import { FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account, Kind } from "../../bindings/my-invests/internal/account/models";
import { Create } from "../../bindings/my-invests/internal/account/service";
import { Money } from "../../bindings/my-invests/internal/holding/models";
import { formatAmount } from "../format";
import { translateError } from "../i18n";

export const accountKinds = [Kind.KindRegular, Kind.KindIKE, Kind.KindIKZE, Kind.KindOther];

type Props = {
  portfolioId: number;
  accounts: Account[];
  cashByAccount: Map<number, Money[]>;
  onChanged: () => void;
};

export function AccountsPanel({ portfolioId, accounts, cashByAccount, onChanged }: Props) {
  const { t } = useTranslation();
  const [name, setName] = useState("");
  const [kind, setKind] = useState<Kind>(Kind.KindRegular);
  const [error, setError] = useState<string | null>(null);

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault();
    try {
      await Create(portfolioId, name, kind);
      setName("");
      setError(null);
      onChanged();
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  return (
    <section className="panel">
      <header className="panel-header">
        <h2>{t("accounts.title")}</h2>
      </header>

      {accounts.some((a) => (cashByAccount.get(a.id) ?? []).some((c) => Number(c.amount) < 0)) && (
        <p className="muted small">{t("accounts.negativeCashHint")}</p>
      )}
      {accounts.length === 0 ? (
        <p className="muted">{t("accounts.empty")}</p>
      ) : (
        <table className="accounts-table">
          <thead>
            <tr>
              <th>{t("accounts.name")}</th>
              <th>{t("accounts.kind")}</th>
              <th className="number">{t("holdings.cash")}</th>
            </tr>
          </thead>
          <tbody>
            {accounts.map((a) => {
              const cash = cashByAccount.get(a.id) ?? [];
              return (
                <tr key={a.id}>
                  <td>{a.name}</td>
                  <td>
                    <span className="badge">{t(`accountKind.${a.kind}`)}</span>
                  </td>
                  <td className="number nowrap">
                    {cash.length === 0
                      ? formatAmount("0")
                      : cash.map((c) => (
                          <div key={c.currency} className={Number(c.amount) < 0 ? "negative" : undefined}>
                            {formatAmount(c.amount, c.currency)}
                          </div>
                        ))}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}

      <form className="inline-form" onSubmit={handleCreate}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={t("accounts.newName")}
          aria-label={t("accounts.newName")}
        />
        <select value={kind} onChange={(e) => setKind(e.target.value as Kind)} aria-label={t("accounts.kind")}>
          {accountKinds.map((k) => (
            <option key={k} value={k}>
              {t(`accountKind.${k}`)}
            </option>
          ))}
        </select>
        <button type="submit">{t("accounts.create")}</button>
      </form>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </section>
  );
}
