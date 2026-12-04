import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Portfolio } from "../bindings/my-invests/internal/portfolio/models";
import { LanguageSwitcher } from "./components/LanguageSwitcher";
import { PortfolioList } from "./components/PortfolioList";
import { PortfolioView } from "./components/PortfolioView";

function App() {
  const { t } = useTranslation();
  const [selected, setSelected] = useState<Portfolio | null>(null);

  return (
    <div className="app">
      <header className="topbar">
        <h1>{t("app.name")}</h1>
        <LanguageSwitcher />
      </header>
      <main className="content">
        <aside className="sidebar">
          <PortfolioList selectedId={selected?.id ?? null} onSelect={setSelected} />
        </aside>
        <div className="main-column">
          {selected ? <PortfolioView portfolio={selected} /> : <p className="muted">{t("portfolios.select")}</p>}
        </div>
      </main>
    </div>
  );
}

export default App;
