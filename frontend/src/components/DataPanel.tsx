import { TFunction } from "i18next";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Counts } from "../../bindings/my-invests/internal/backup/models";
import { ExportBackup, ExportOperationsCSV, RestoreBackup } from "../../bindings/my-invests/internal/backup/service";
import { Portfolio } from "../../bindings/my-invests/internal/portfolio/models";
import { translateError } from "../i18n";

type Message = { text: string; path?: string; reload?: boolean };

function describe(counts: Counts, t: TFunction): string {
  return Object.entries(counts ?? {})
    .map(([table, count]) => t(`data.tables.${table}`, { count }))
    .join(", ");
}

export function DataPanel({ portfolio }: { portfolio: Portfolio }) {
  const { t } = useTranslation();
  const [message, setMessage] = useState<Message | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [confirmingRestore, setConfirmingRestore] = useState(false);
  const [busy, setBusy] = useState(false);

  const run = async (action: () => Promise<Message | null>) => {
    setBusy(true);
    setError(null);
    try {
      const result = await action();
      if (result) setMessage(result);
    } catch (err) {
      setError(translateError(t, err));
    } finally {
      setBusy(false);
      setConfirmingRestore(false);
    }
  };

  const exportBackup = () =>
    run(async () => {
      const result = await ExportBackup();
      return result.path ? { text: t("data.backupSaved", { contents: describe(result.counts, t) }), path: result.path } : null;
    });

  const restoreBackup = () =>
    run(async () => {
      const result = await RestoreBackup();
      if (!result.safetyCopyPath) return null;
      return {
        text: t("data.restored", { contents: describe(result.counts, t) }),
        path: result.safetyCopyPath,
        reload: true,
      };
    });

  const exportCSV = () =>
    run(async () => {
      const result = await ExportOperationsCSV(portfolio.id, portfolio.name);
      return result.path ? { text: t("data.csvSaved", { contents: describe(result.counts, t) }), path: result.path } : null;
    });

  return (
    <div className="stack">
      {message && (
        <section className="panel notice">
          <p>{message.text}</p>
          {message.path && <p className="muted small nowrap-ellipsis" title={message.path}>{message.path}</p>}
          {message.reload && (
            <button type="button" onClick={() => window.location.reload()}>
              {t("data.reload")}
            </button>
          )}
        </section>
      )}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      <section className="panel stack">
        <h3>{t("data.backupTitle")}</h3>
        <p className="muted">{t("data.backupHint")}</p>
        <div>
          <button type="button" onClick={exportBackup} disabled={busy}>
            {t("data.backupButton")}
          </button>
        </div>
      </section>

      <section className="panel stack">
        <h3>{t("data.restoreTitle")}</h3>
        <p className="muted">{t("data.restoreHint")}</p>
        <div className="actions">
          {confirmingRestore ? (
            <>
              <button type="button" className="danger-button" onClick={restoreBackup} disabled={busy}>
                {t("data.restoreConfirm")}
              </button>
              <button type="button" className="secondary" onClick={() => setConfirmingRestore(false)} disabled={busy}>
                {t("import.cancel")}
              </button>
            </>
          ) : (
            <button type="button" className="secondary" onClick={() => setConfirmingRestore(true)} disabled={busy}>
              {t("data.restoreButton")}
            </button>
          )}
        </div>
      </section>

      <section className="panel stack">
        <h3>{t("data.csvTitle")}</h3>
        <p className="muted">{t("data.csvHint", { portfolio: portfolio.name })}</p>
        <div>
          <button type="button" className="secondary" onClick={exportCSV} disabled={busy}>
            {t("data.csvButton")}
          </button>
        </div>
      </section>
    </div>
  );
}
