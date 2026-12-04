import { FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Account, Kind } from "../../bindings/my-invests/internal/account/models";
import { Create } from "../../bindings/my-invests/internal/account/service";
import { translateError } from "../i18n";

export const accountKinds = [Kind.KindRegular, Kind.KindIKE, Kind.KindIKZE, Kind.KindOther];

type Props = {
  portfolioId: number;
  accounts: Account[];
  onChanged: () => void;
};

export function AccountsPanel({ portfolioId, accounts, onChanged }: Props) {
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

      {accounts.length === 0 ? (
        <p className="muted">{t("accounts.empty")}</p>
      ) : (
        <ul className="plain-list">
          {accounts.map((a) => (
            <li key={a.id}>
              {a.name} <span className="badge">{t(`accountKind.${a.kind}`)}</span>
            </li>
          ))}
        </ul>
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
