import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Type } from "../bindings/my-invests/internal/operation/models";
import { Portfolio } from "../bindings/my-invests/internal/portfolio/models";
import { List as ListPortfolios } from "../bindings/my-invests/internal/portfolio/service";
import { PortfolioSwitcher } from "./components/PortfolioSwitcher";
import { MarketSuggestions } from "./components/MarketSuggestions";
import { PortfolioView } from "./components/PortfolioView";
import { QuickAction, QuickAddMenu } from "./components/QuickAddMenu";
import { Section, Sidebar } from "./components/Sidebar";
import { translateError } from "./i18n";

function App() {
  const { t } = useTranslation();
  const [portfolios, setPortfolios] = useState<Portfolio[] | null>(null);
  const [selected, setSelected] = useState<Portfolio | null>(null);
  const [section, setSection] = useState<Section>("holdings");
  const [creatingPortfolio, setCreatingPortfolio] = useState(false);
  // A new object on every request, so choosing the same type twice reopens the form.
  const [requestedOperation, setRequestedOperation] = useState<{ type: Type } | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleQuickAction = (action: QuickAction) => {
    if (action === "portfolio") {
      setCreatingPortfolio(true);
      return;
    }
    setSection("operations");
    setRequestedOperation({ type: action });
  };

  const reload = () =>
    ListPortfolios()
      .then((list) => {
        const loaded = list ?? [];
        setPortfolios(loaded);
        setSelected((current) => loaded.find((p) => p.id === current?.id) ?? loaded[0] ?? null);
      })
      .catch((err) => setError(translateError(t, err)));

  useEffect(() => {
    reload();
  }, []);

  return (
    <div className="app">
      <MarketSuggestions />
      <Sidebar active={section} disabled={!selected} onChange={setSection} />
      <div className="workspace">
        <header className="topbar">
          {portfolios && (
            <PortfolioSwitcher
              portfolios={portfolios}
              selected={selected}
              creating={creatingPortfolio}
              onCreatingChange={setCreatingPortfolio}
              onSelect={setSelected}
              onCreated={(created) => {
                setSelected(created);
                reload();
              }}
            />
          )}
          <QuickAddMenu canAddOperation={selected !== null} onSelect={handleQuickAction} />
        </header>
        <main className="content">
          {error && (
            <p className="error" role="alert">
              {error}
            </p>
          )}
          {selected ? (
            <PortfolioView
              portfolio={selected}
              section={section}
              onSectionChange={setSection}
              requestedOperation={requestedOperation}
            />
          ) : (
            portfolios && <p className="muted">{t("portfolios.empty")}</p>
          )}
        </main>
      </div>
    </div>
  );
}

export default App;
