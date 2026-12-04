import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Type } from "../../bindings/my-invests/internal/operation/models";

export type QuickAction = "portfolio" | Type;

const operationActions: Type[] = [Type.TypeDeposit, Type.TypeWithdrawal, Type.TypeBuy, Type.TypeSell, Type.TypeDividend];

type Props = {
  canAddOperation: boolean;
  onSelect: (action: QuickAction) => void;
};

export function QuickAddMenu({ canAddOperation, onSelect }: Props) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const container = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const closeOnOutsideClick = (e: MouseEvent) => {
      if (!container.current?.contains(e.target as Node)) setOpen(false);
    };
    const closeOnEscape = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", closeOnOutsideClick);
    document.addEventListener("keydown", closeOnEscape);
    return () => {
      document.removeEventListener("mousedown", closeOnOutsideClick);
      document.removeEventListener("keydown", closeOnEscape);
    };
  }, [open]);

  const choose = (action: QuickAction) => {
    setOpen(false);
    onSelect(action);
  };

  return (
    <div className="dropdown" ref={container}>
      <button
        type="button"
        className="secondary icon-button"
        onClick={() => setOpen(!open)}
        aria-haspopup="menu"
        aria-expanded={open}
        title={t("quickAdd.title")}
      >
        +
      </button>
      {open && (
        <div className="dropdown-menu" role="menu">
          <button type="button" role="menuitem" onClick={() => choose("portfolio")}>
            {t("quickAdd.portfolio")}
          </button>
          {canAddOperation && <div className="dropdown-separator" />}
          {canAddOperation &&
            operationActions.map((type) => (
              <button key={type} type="button" role="menuitem" onClick={() => choose(type)}>
                {t(`quickAdd.${type}`)}
              </button>
            ))}
        </div>
      )}
    </div>
  );
}
