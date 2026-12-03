import { useTranslation } from "react-i18next";
import { LanguageSwitcher } from "./components/LanguageSwitcher";
import { PortfolioList } from "./components/PortfolioList";

function App() {
  const { t } = useTranslation();

  return (
    <div className="app">
      <header className="topbar">
        <h1>{t("app.name")}</h1>
        <LanguageSwitcher />
      </header>
      <main className="content">
        <PortfolioList />
      </main>
    </div>
  );
}

export default App;
