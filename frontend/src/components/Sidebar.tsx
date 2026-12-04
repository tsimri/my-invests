import { useTranslation } from "react-i18next";
import { LanguageSwitcher } from "./LanguageSwitcher";

export const sections = ["holdings", "operations", "assets", "accounts", "import"] as const;
export type Section = (typeof sections)[number];

type Props = {
  active: Section;
  disabled: boolean;
  onChange: (section: Section) => void;
};

export function Sidebar({ active, disabled, onChange }: Props) {
  const { t } = useTranslation();

  return (
    <aside className="sidebar">
      <div className="brand">{t("app.name")}</div>
      <nav className="menu">
        <div className="menu-group">{t("menu.portfolio")}</div>
        {sections.map((section) => (
          <button
            key={section}
            type="button"
            className={section === active ? "menu-item active" : "menu-item"}
            onClick={() => onChange(section)}
            disabled={disabled}
          >
            {t(`menu.${section}`)}
          </button>
        ))}
      </nav>
      <div className="sidebar-footer">
        <LanguageSwitcher />
      </div>
    </aside>
  );
}
