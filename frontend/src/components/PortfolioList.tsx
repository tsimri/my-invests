import { FormEvent, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Portfolio } from "../../bindings/my-invests/internal/portfolio/models";
import { Create, List } from "../../bindings/my-invests/internal/portfolio/service";
import { translateError } from "../i18n";

type Props = {
  selectedId: number | null;
  onSelect: (portfolio: Portfolio) => void;
};

export function PortfolioList({ selectedId, onSelect }: Props) {
  const { t } = useTranslation();
  const [portfolios, setPortfolios] = useState<Portfolio[]>([]);
  const [newName, setNewName] = useState("");
  const [error, setError] = useState<string | null>(null);

  const reload = () =>
    List()
      .then((list) => setPortfolios(list ?? []))
      .catch((err) => setError(translateError(t, err)));

  useEffect(() => {
    reload();
  }, []);

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault();
    try {
      const created = await Create(newName);
      setNewName("");
      setError(null);
      await reload();
      onSelect(created);
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  return (
    <section className="panel">
      <header className="panel-header">
        <h2>{t("portfolios.title")}</h2>
        <span className="muted">{t("portfolios.count", { count: portfolios.length })}</span>
      </header>

      {portfolios.length === 0 ? (
        <p className="muted">{t("portfolios.empty")}</p>
      ) : (
        <ul className="portfolio-list">
          {portfolios.map((p) => (
            <li key={p.id}>
              <button
                type="button"
                className={p.id === selectedId ? "list-item selected" : "list-item"}
                onClick={() => onSelect(p)}
              >
                {p.name}
              </button>
            </li>
          ))}
        </ul>
      )}

      <form className="inline-form" onSubmit={handleCreate}>
        <input
          value={newName}
          onChange={(e) => setNewName(e.target.value)}
          placeholder={t("portfolios.newName")}
          aria-label={t("portfolios.newName")}
        />
        <button type="submit">{t("portfolios.create")}</button>
      </form>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </section>
  );
}
