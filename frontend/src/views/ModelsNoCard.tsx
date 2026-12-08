// Models without a supported card to read (board 175): no NVIDIA card, or
// one that could not be read. Every state has a way on: Check again reads
// the card again, Open log folder shows why, a table says what still works,
// and the owner's own model server stays reachable, since it needs no card
// here; once it is set, the purposes it runs are offered as usual.

import type { ComponentChildren, JSX } from "preact";
import { useEffect } from "preact/hooks";
import { t } from "../i18n";
import * as models from "../models";
import * as queue from "../queue";
import * as server from "../modelserver";
import { Button, Card, EmptyState, Table, type TableRow } from "../ui";
import { OwnServer } from "./ModelServer";

/** A row of the table of what works without a card: the purposes and how they fare. */
interface Fares {
  key: string;
  purpose: string;
  fare: string;
  off: boolean;
}

const COLUMNS = [
  { key: "purpose", label: "", width: "minmax(0, 1fr)" },
  { key: "fare", label: "", width: "minmax(0, 1.6fr)" },
] as const;

/** The table's rows: what is off, what goes through the owner's server, what works as before. */
function fares(): Fares[] {
  return [
    { key: "off", purpose: t("models.nocard.row.off"), fare: t("models.nocard.fare.off"), off: true },
    { key: "server", purpose: t("models.nocard.row.server"), fare: t("models.nocard.fare.server"), off: false },
    { key: "before", purpose: t("models.nocard.row.before"), fare: t("models.nocard.fare.before"), off: false },
  ];
}

/** A row as the table draws it: the purposes that are off in warn. */
const draw = (f: Fares): TableRow => ({ key: f.key, cells: [f.purpose, f.fare], ...(f.off ? { tone: "warn" } : {}) });

/** What works without an NVIDIA card. */
function FaresTable(): JSX.Element {
  const columns = COLUMNS.map((c) => ({
    ...c,
    label: c.key === "purpose" ? t("models.nocard.col.purpose") : t("models.nocard.col.fare"),
  }));
  return <Table columns={columns} rows={fares()} draw={draw} wrap aria-label={t("models.nocard.table")} />;
}

export interface ModelsNoCardProps {
  /** Why the card is in the way: none found, or it could not be read. */
  look: "noCard" | "noReading";
  /** The purposes the owner's server runs, drawn once it is set. */
  purposes: ComponentChildren;
}

/** The empty state with Check again and Open log folder, what still works, and the owner's own server. */
export function ModelsNoCard({ look, purposes }: ModelsNoCardProps): JSX.Element {
  useEffect(() => server.follow(), []);
  const own = server.status.value?.kind === "own";
  return (
    <>
      <EmptyState
        icon={look === "noCard" ? "box" : "alert"}
        title={t(look === "noCard" ? "models.off.noCard.title" : "models.off.noReading.title")}
        action={t("models.off.checkAgain")}
        onAction={() => void models.load()}
      >
        {t(look === "noCard" ? "models.off.noCard" : "models.off.noReading")}
      </EmptyState>
      <div class="models__nocard-log">
        <Button size="sm" variant="plain" onClick={() => void queue.showLog()}>
          {t("action.openLogFolder")}
        </Button>
      </div>
      <FaresTable />
      {own ? (
        purposes
      ) : (
        <Card level={2} title={t("models.nocard.server.title")} lead={t("models.nocard.server.lead")}>
          <OwnServer />
        </Card>
      )}
    </>
  );
}
