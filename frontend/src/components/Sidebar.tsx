import { useTranslation } from "react-i18next";
import { LanguageSwitcher } from "./LanguageSwitcher";

const menuGroups = [
  { name: "portfolio", sections: ["holdings", "operations", "assets", "accounts", "import"] },
  { name: "data", sections: ["data"] },
] as const;

export type Section = (typeof menuGroups)[number]["sections"][number];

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
        {menuGroups.map((group) => (
          <div key={group.name} className="menu-section">
            <div className="menu-group">{t(`menu.${group.name}`)}</div>
            {group.sections.map((section) => (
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
          </div>
        ))}
      </nav>
      <div className="sidebar-footer">
        <LanguageSwitcher />
      </div>
    </aside>
  );
}
