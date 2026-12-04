import { Fragment, ReactNode, useState } from "react";
import { useTranslation } from "react-i18next";
import { Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import { Position, Summary } from "../../bindings/my-invests/internal/holding/models";
import { formatAmount, formatQuantity } from "../format";

const baseCurrency = "PLN";
const cashGroup = "cash";
const groupOrder: string[] = [
  cashGroup,
  AssetKind.KindStock,
  AssetKind.KindETF,
  AssetKind.KindTreasuryBond,
  AssetKind.KindMetal,
  AssetKind.KindRealEstate,
  AssetKind.KindCrypto,
  AssetKind.KindOther,
];

type Row = {
  key: string;
  label: string;
  account: string; // empty for the cash row, which sums all accounts
  hint?: string;
  position: Position | null; // null for a cash row
  cost: number;
  currency: string;
};

type Group = { kind: string; rows: Row[]; cost: number; realized: number; dividends: number };

const dayMs = 24 * 60 * 60 * 1000;

function daysSince(openedAt: string): number {
  return Math.floor((Date.now() - new Date(openedAt).getTime()) / dayMs);
}

// Totals and shares only add up amounts in the base currency; mixing currencies
// needs exchange rates, which arrive with quotes.
function inBase(row: Row, value: number): number {
  return row.currency === baseCurrency ? value : 0;
}

function buildGroups(summary: Summary, showClosed: boolean, cashLabel: string): Group[] {
  const groups = new Map<string, Group>();
  const add = (kind: string, row: Row) => {
    const group = groups.get(kind) ?? { kind, rows: [], cost: 0, realized: 0, dividends: 0 };
    group.rows.push(row);
    group.cost += inBase(row, row.cost);
    group.realized += inBase(row, Number(row.position?.realizedGain ?? 0));
    group.dividends += inBase(row, Number(row.position?.dividends ?? 0));
    groups.set(kind, group);
  };

  // Like myfund, cash is one row per currency; the split per account is in the hint and in Accounts.
  const cashByCurrency = new Map<string, { amount: number; parts: string[] }>();
  for (const account of summary.accounts ?? []) {
    for (const cash of account.cash ?? []) {
      const entry = cashByCurrency.get(cash.currency) ?? { amount: 0, parts: [] };
      entry.amount += Number(cash.amount);
      entry.parts.push(`${account.name}: ${formatAmount(cash.amount, cash.currency)}`);
      cashByCurrency.set(cash.currency, entry);
    }
  }
  for (const [currency, entry] of [...cashByCurrency].sort(([a], [b]) => a.localeCompare(b))) {
    add(cashGroup, {
      key: `cash-${currency}`,
      label: currency === baseCurrency ? cashLabel : `${cashLabel} ${currency}`,
      account: "",
      hint: entry.parts.join("\n"),
      position: null,
      cost: entry.amount,
      currency,
    });
  }

  for (const account of summary.accounts ?? []) {
    for (const p of account.positions ?? []) {
      const open = Number(p.quantity) !== 0;
      if (!open && !showClosed) continue;
      add(p.kind, {
        key: `${account.accountId}-${p.assetId}`,
        label: p.name === p.symbol ? p.name : `${p.name} (${p.symbol})`,
        account: account.name,
        position: p,
        cost: open ? Number(p.cost) : 0,
        currency: p.currency,
      });
    }
  }

  for (const group of groups.values()) {
    group.rows.sort((a, b) => a.label.localeCompare(b.label) || a.account.localeCompare(b.account));
  }
  return groupOrder.filter((kind) => groups.has(kind)).map((kind) => groups.get(kind)!);
}

function share(part: number, whole: number): string {
  return whole === 0 ? "" : formatAmount(String((part / whole) * 100));
}

function signed(value: number | string, currency?: string) {
  const n = Number(value);
  return <span className={n < 0 ? "negative" : n > 0 ? "positive" : undefined}>{formatAmount(String(n), currency)}</span>;
}

export function HoldingsPanel({ summary }: { summary: Summary }) {
  const { t } = useTranslation();
  const [showClosed, setShowClosed] = useState(false);
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});

  const groups = buildGroups(summary, showClosed, t("holdings.cashRow"));
  const total = groups.reduce((sum, g) => sum + g.cost, 0);
  const realized = groups.reduce((sum, g) => sum + g.realized, 0);
  const dividends = groups.reduce((sum, g) => sum + g.dividends, 0);
  const totals = summary.totals ?? [];

  if (groups.length === 0) {
    return <p className="muted">{t("holdings.empty")}</p>;
  }

  return (
    <div className="stack">
      {totals.map((totalsRow) => (
        <div key={totalsRow.currency} className="kpis">
          <Kpi label={t("holdings.netDeposits")} value={formatAmount(totalsRow.netDeposits, totalsRow.currency)} />
          <Kpi label={t("holdings.cost")} value={formatAmount(totalsRow.cost, totalsRow.currency)} />
          <Kpi label={t("holdings.cash")} value={formatAmount(totalsRow.cash, totalsRow.currency)} />
          <Kpi label={t("holdings.realizedGain")} value={signed(totalsRow.realizedGain, totalsRow.currency)} />
          <Kpi label={t("holdings.dividends")} value={formatAmount(totalsRow.dividends, totalsRow.currency)} />
        </div>
      ))}

      <div className="toolbar">
        <label className="checkbox">
          <input type="checkbox" checked={showClosed} onChange={(e) => setShowClosed(e.target.checked)} />
          {t("holdings.showClosed")}
        </label>
        <span className="muted small">{t("holdings.valuationLater")}</span>
      </div>

      <div className="table-scroll panel flush">
        <table className="holdings">
          <thead>
            <tr>
              <th>{t("operations.asset")}</th>
              <th className="number">{t("holdings.quantity")}</th>
              <th className="number">{t("holdings.averagePrice")}</th>
              <th className="number">
                {t("holdings.cost")} [{baseCurrency}]
              </th>
              <th className="number" title={t("holdings.shareHint")}>
                {t("holdings.share")} [%]
              </th>
              <th className="number">{t("holdings.period")}</th>
              <th className="number">
                {t("holdings.realizedGain")} [{baseCurrency}]
              </th>
              <th className="number">
                {t("holdings.dividends")} [{baseCurrency}]
              </th>
            </tr>
          </thead>
          <tbody>
            <tr className="total-row">
              <td>{t("holdings.wholePortfolio")}</td>
              <td />
              <td />
              <td className="number nowrap">{formatAmount(String(total))}</td>
              <td className="number">{total !== 0 && formatAmount("100")}</td>
              <td />
              <td className="number nowrap">{signed(realized)}</td>
              <td className="number nowrap">{formatAmount(String(dividends))}</td>
            </tr>

            {groups.map((group) => (
              <Fragment key={group.kind}>
                <tr className="group-row">
                  <td>
                    <button
                      type="button"
                      className="link toggle"
                      onClick={() => setCollapsed((prev) => ({ ...prev, [group.kind]: !prev[group.kind] }))}
                      aria-expanded={!collapsed[group.kind]}
                    >
                      {collapsed[group.kind] ? "+" : "−"}
                    </button>
                    {group.kind === cashGroup ? t("holdings.cashGroup") : t(`assetKind.${group.kind}`)}
                  </td>
                  <td />
                  <td />
                  <td className="number nowrap">{formatAmount(String(group.cost))}</td>
                  <td className="number">{share(group.cost, total)}</td>
                  <td />
                  <td className="number nowrap">{group.kind !== cashGroup && signed(group.realized)}</td>
                  <td className="number nowrap">{group.kind !== cashGroup && formatAmount(String(group.dividends))}</td>
                </tr>

                {!collapsed[group.kind] &&
                  group.rows.map((row) => <HoldingRow key={row.key} row={row} total={total} />)}
              </Fragment>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function HoldingRow({ row, total }: { row: Row; total: number }) {
  const { t } = useTranslation();
  const p = row.position;
  const open = p !== null && Number(p.quantity) !== 0;
  const foreign = row.currency !== baseCurrency;

  return (
    <tr className={p !== null && !open ? "closed" : undefined}>
      <td title={row.hint}>
        {row.label} {row.account && <span className="muted">({row.account})</span>}
        {(p?.warnings ?? []).map((w) => (
          <span key={w} className="badge warning" title={t(`holdingWarning.${w}.hint`)}>
            {t(`holdingWarning.${w}.label`)}
          </span>
        ))}
      </td>
      <td className="number">{p && formatQuantity(p.quantity)}</td>
      <td className="number nowrap">{open && formatAmount(p.averagePrice, foreign ? row.currency : undefined)}</td>
      <td className={row.cost < 0 ? "number nowrap negative" : "number nowrap"}>
        {formatAmount(String(row.cost), foreign ? row.currency : undefined)}
      </td>
      <td className="number">{!foreign && share(row.cost, total)}</td>
      <td className="number">{open && p.openedAt && daysSince(p.openedAt)}</td>
      <td className="number nowrap">{p && signed(p.realizedGain, foreign ? row.currency : undefined)}</td>
      <td className="number nowrap">{p && formatAmount(p.dividends, foreign ? row.currency : undefined)}</td>
    </tr>
  );
}

function Kpi({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="kpi">
      <div className="muted small">{label}</div>
      <div className="kpi-value">{value}</div>
    </div>
  );
}
