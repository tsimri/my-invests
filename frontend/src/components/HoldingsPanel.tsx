import { Fragment, ReactNode, useState } from "react";
import { useTranslation } from "react-i18next";
import { Kind as AssetKind } from "../../bindings/my-invests/internal/asset/models";
import { Position, Summary } from "../../bindings/my-invests/internal/holding/models";
import { formatAmount, formatQuantity } from "../format";
import { IconButton } from "./Icon";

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

export type HoldingAction =
  | { kind: "buy" | "sell" | "history"; position: Position; accountId: number; label: string }
  | { kind: "deposit" | "withdrawal" | "cashHistory" };

type Row = {
  key: string;
  accountId: number;
  label: string;
  account: string; // empty for the cash row, which sums all accounts
  hint?: string;
  position: Position | null; // null for a cash row
  value: number; // market value, or cost when there is no usable price
  priced: boolean;
  cost: number;
  currency: string;
};

type Group = { key: string; kind: string; market: string; rows: Row[]; value: number; pricedGain: number; pricedCost: number; realized: number; dividends: number };

const dayMs = 24 * 60 * 60 * 1000;

function daysSince(openedAt: string): number {
  return Math.floor((Date.now() - new Date(openedAt).getTime()) / dayMs);
}

// Totals and shares only add up amounts in the base currency; mixing currencies
// needs exchange rates.
function inBase(row: Row, value: number): number {
  return row.currency === baseCurrency ? value : 0;
}

function buildGroups(summary: Summary, showClosed: boolean, cashLabel: string): Group[] {
  const groups = new Map<string, Group>();
  const add = (kind: string, market: string, row: Row) => {
    const key = `${kind}|${market}`;
    const group = groups.get(key) ?? { key, kind, market, rows: [], value: 0, pricedGain: 0, pricedCost: 0, realized: 0, dividends: 0 };
    group.rows.push(row);
    group.value += inBase(row, row.value);
    if (row.position && row.priced) {
      group.pricedGain += inBase(row, row.value - row.cost);
      group.pricedCost += inBase(row, row.cost);
    }
    group.realized += inBase(row, Number(row.position?.realizedGain ?? 0));
    group.dividends += inBase(row, Number(row.position?.dividends ?? 0));
    groups.set(key, group);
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
    add(cashGroup, "", {
      key: `cash-${currency}`,
      accountId: 0,
      label: currency === baseCurrency ? cashLabel : `${cashLabel} ${currency}`,
      account: "",
      hint: entry.parts.join("\n"),
      position: null,
      value: entry.amount,
      priced: true,
      cost: entry.amount,
      currency,
    });
  }

  for (const account of summary.accounts ?? []) {
    for (const p of account.positions ?? []) {
      const open = Number(p.quantity) !== 0;
      if (!open && !showClosed) continue;
      const cost = open ? Number(p.cost) : 0;
      add(p.kind, p.market, {
        key: `${account.accountId}-${p.assetId}`,
        accountId: account.accountId,
        label: p.name === p.symbol ? p.name : `${p.name} (${p.symbol})`,
        account: account.name,
        position: p,
        value: p.value !== "" ? Number(p.value) : cost,
        priced: p.value !== "",
        cost,
        currency: p.currency,
      });
    }
  }

  for (const group of groups.values()) {
    group.rows.sort((a, b) => a.label.localeCompare(b.label) || a.account.localeCompare(b.account));
  }
  // Asset types keep a fixed order; markets within a type are alphabetical, unassigned first.
  return [...groups.values()].sort(
    (a, b) => groupOrder.indexOf(a.kind) - groupOrder.indexOf(b.kind) || a.market.localeCompare(b.market),
  );
}

function percent(part: number, whole: number): string {
  return whole === 0 ? "" : formatAmount(String((part / whole) * 100));
}

function signed(value: number | string, currency?: string) {
  const n = Number(value);
  return <span className={n < 0 ? "negative" : n > 0 ? "positive" : undefined}>{formatAmount(String(n), currency)}</span>;
}

type Props = {
  summary: Summary;
  onAction: (action: HoldingAction) => void;
};

export function HoldingsPanel({ summary, onAction }: Props) {
  const { t } = useTranslation();
  const [showClosed, setShowClosed] = useState(false);
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});

  const groups = buildGroups(summary, showClosed, t("holdings.cashRow"));
  const totals = summary.totals ?? [];
  const base = totals.find((row) => row.currency === baseCurrency);
  const total = groups.reduce((sum, g) => sum + g.value, 0);
  const realized = groups.reduce((sum, g) => sum + g.realized, 0);
  const dividends = groups.reduce((sum, g) => sum + g.dividends, 0);
  const unpriced = totals.reduce((sum, row) => sum + row.unpricedPositions, 0);

  if (groups.length === 0) {
    return <p className="muted">{t("holdings.empty")}</p>;
  }

  return (
    <div className="stack">
      {totals.map((row) => (
        <div key={row.currency} className="kpis">
          <Kpi
            label={t("holdings.portfolioValue")}
            value={formatAmount(String(Number(row.value) + Number(row.cash)), row.currency)}
          />
          <Kpi label={t("holdings.netDeposits")} value={formatAmount(row.netDeposits, row.currency)} />
          <Kpi label={t("holdings.totalGain")} value={signed(row.totalGain, row.currency)} />
          <Kpi label={t("holdings.unrealizedGain")} value={signed(row.unrealizedGain, row.currency)} />
          <Kpi label={t("holdings.realizedGain")} value={signed(row.realizedGain, row.currency)} />
          <Kpi label={t("holdings.dividends")} value={formatAmount(row.dividends, row.currency)} />
        </div>
      ))}

      <div className="toolbar">
        <label className="checkbox">
          <input type="checkbox" checked={showClosed} onChange={(e) => setShowClosed(e.target.checked)} />
          {t("holdings.showClosed")}
        </label>
        {unpriced > 0 && <span className="muted small">{t("holdings.unpricedHint", { count: unpriced })}</span>}
      </div>

      <div className="table-scroll panel flush">
        <table className="holdings">
          <thead>
            <tr>
              <th>{t("operations.asset")}</th>
              <th>{t("holdings.actions")}</th>
              <th className="number">{t("holdings.quantity")}</th>
              <th className="number">{t("holdings.averagePrice")}</th>
              <th className="number">{t("holdings.currentPrice")}</th>
              <th>{t("holdings.priceDate")}</th>
              <th className="number">
                {t("holdings.value")} [{baseCurrency}]
              </th>
              <th className="number">{t("holdings.share")} [%]</th>
              <th className="number">
                {t("holdings.gain")} [{baseCurrency}]
              </th>
              <th className="number">{t("holdings.return")} [%]</th>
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
              <td colSpan={5} />
              <td className="number nowrap">{formatAmount(String(total))}</td>
              <td className="number">{total !== 0 && formatAmount("100")}</td>
              <td className="number nowrap" title={t("holdings.totalGainHint")}>
                {base && signed(base.totalGain)}
              </td>
              <td className="number" title={t("holdings.totalReturnHint")}>
                {base && Number(base.netDeposits) > 0 && signed(percent(Number(base.totalGain), Number(base.netDeposits)))}
              </td>
              <td />
              <td className="number nowrap">{signed(realized)}</td>
              <td className="number nowrap">{formatAmount(String(dividends))}</td>
            </tr>

            {groups.map((group) => {
              const isCash = group.kind === cashGroup;
              return (
                <Fragment key={group.key}>
                  <tr className="group-row">
                    <td>
                      <button
                        type="button"
                        className="link toggle"
                        onClick={() => setCollapsed((prev) => ({ ...prev, [group.key]: !prev[group.key] }))}
                        aria-expanded={!collapsed[group.key]}
                      >
                        {collapsed[group.key] ? "+" : "−"}
                      </button>
                      {isCash ? t("holdings.cashGroup") : t(`assetKind.${group.kind}`)}
                      {group.market && ` ${group.market}`}
                      <span className="muted small group-count">{group.rows.length}</span>
                    </td>
                    <td colSpan={5} />
                    <td className="number nowrap">{formatAmount(String(group.value))}</td>
                    <td className="number">{percent(group.value, total)}</td>
                    <td className="number nowrap">{!isCash && group.pricedCost > 0 && signed(group.pricedGain)}</td>
                    <td className="number">
                      {!isCash && group.pricedCost > 0 && signed(percent(group.pricedGain, group.pricedCost))}
                    </td>
                    <td />
                    <td className="number nowrap">{!isCash && signed(group.realized)}</td>
                    <td className="number nowrap">{!isCash && formatAmount(String(group.dividends))}</td>
                  </tr>

                  {!collapsed[group.key] && group.rows.map((row) => <HoldingRow key={row.key} row={row} total={total} onAction={onAction} />)}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function HoldingRow({ row, total, onAction }: { row: Row; total: number; onAction: (action: HoldingAction) => void }) {
  const { t } = useTranslation();
  const p = row.position;
  const open = p !== null && Number(p.quantity) !== 0;
  const foreign = row.currency !== baseCurrency;
  const currency = foreign ? row.currency : undefined;
  const act = (kind: "buy" | "sell" | "history") =>
    p && onAction({ kind, position: p, accountId: row.accountId, label: `${row.label} (${row.account})` });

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
      <td className="nowrap icon-actions">
        {p ? (
          <>
            <IconButton icon="buy" tone="positive" label={t("holdings.action.buy")} onClick={() => act("buy")} />
            {open && <IconButton icon="sell" tone="negative" label={t("holdings.action.sell")} onClick={() => act("sell")} />}
            <IconButton icon="history" tone="accent" label={t("holdings.action.history")} onClick={() => act("history")} />
          </>
        ) : (
          <>
            <IconButton icon="deposit" tone="positive" label={t("holdings.action.deposit")} onClick={() => onAction({ kind: "deposit" })} />
            <IconButton icon="withdrawal" tone="negative" label={t("holdings.action.withdrawal")} onClick={() => onAction({ kind: "withdrawal" })} />
            <IconButton icon="history" tone="accent" label={t("holdings.action.cashHistory")} onClick={() => onAction({ kind: "cashHistory" })} />
          </>
        )}
      </td>
      <td className="number">{p && formatQuantity(p.quantity)}</td>
      <td className="number nowrap">{open && formatAmount(p.averagePrice, currency)}</td>
      <td className="number nowrap">{open && p.price && formatAmount(p.price, currency)}</td>
      <td className="nowrap">{open && p.priceDate}</td>
      <td
        className={`number nowrap${row.value < 0 ? " negative" : ""}${row.priced ? "" : " unpriced"}`}
        title={row.priced ? undefined : t("holdings.atCostHint")}
      >
        {(open || !p) && formatAmount(String(row.value), currency)}
      </td>
      <td className="number">{(open || !p) && !foreign && percent(row.value, total)}</td>
      <td className="number nowrap">{open && p.unrealizedGain && signed(p.unrealizedGain, currency)}</td>
      <td className="number">{open && p.returnPercent && signed(p.returnPercent)}</td>
      <td className="number">{open && p.openedAt && daysSince(p.openedAt)}</td>
      <td className="number nowrap">{p && signed(p.realizedGain, currency)}</td>
      <td className="number nowrap">{p && formatAmount(p.dividends, currency)}</td>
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
