import { FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Portfolio } from "../../bindings/my-invests/internal/portfolio/models";
import { Create } from "../../bindings/my-invests/internal/portfolio/service";
import { translateError } from "../i18n";

type Props = {
  portfolios: Portfolio[];
  selected: Portfolio | null;
  creating: boolean;
  onCreatingChange: (creating: boolean) => void;
  onSelect: (portfolio: Portfolio) => void;
  onCreated: (portfolio: Portfolio) => void;
};

export function PortfolioSwitcher({ portfolios, selected, creating, onCreatingChange, onSelect, onCreated }: Props) {
  const { t } = useTranslation();
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault();
    try {
      const created = await Create(name);
      setName("");
      setError(null);
      onCreatingChange(false);
      onCreated(created);
    } catch (err) {
      setError(translateError(t, err));
    }
  };

  return (
    <div className="portfolio-switcher">
      {portfolios.length > 0 && (
        <select
          className="portfolio-select"
          value={selected?.id ?? ""}
          onChange={(e) => {
            const portfolio = portfolios.find((p) => p.id === Number(e.target.value));
            if (portfolio) onSelect(portfolio);
          }}
          aria-label={t("portfolios.title")}
        >
          {portfolios.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      )}

      {(creating || portfolios.length === 0) && (
        <form className="inline-form" onSubmit={handleCreate}>
          <input
            autoFocus
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder={t("portfolios.newName")}
            aria-label={t("portfolios.newName")}
          />
          <button type="submit">{t("portfolios.create")}</button>
          {portfolios.length > 0 && (
            <button type="button" className="secondary" onClick={() => onCreatingChange(false)}>
              {t("import.cancel")}
            </button>
          )}
        </form>
      )}
      {error && (
        <span className="error" role="alert">
          {error}
        </span>
      )}
    </div>
  );
}
