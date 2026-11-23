import { Icon } from "./Icon";

export interface BreadcrumbsProps {
  /** The path, from the drive to the current folder. */
  items: readonly string[];
  /** Short word at the right: Library when the folder is in the library. */
  badge?: string;
  /** Names the landmark. Default "Folder path". */
  "aria-label"?: string;
  /** Called with the position of the part that was clicked, the current one included. */
  onNavigate?: (index: number) => void;
}

export interface CrumbProps {
  label: string;
  current: boolean;
  onClick: () => void;
}

function Crumb({ label, current, onClick }: CrumbProps) {
  return (
    <>
      <button
        type="button"
        class={current ? "ap-crumb is-current" : "ap-crumb"}
        aria-current={current ? "page" : undefined}
        onClick={onClick}
      >
        {label}
      </button>
      {current ? null : <Icon name="chevron-right" size={12} />}
    </>
  );
}

export function Breadcrumbs({ items, badge, onNavigate, ...rest }: BreadcrumbsProps) {
  return (
    <nav class="ap-crumbs" aria-label={rest["aria-label"] ?? "Folder path"}>
      {items.map((label, i) => (
        <Crumb key={i} label={label} current={i === items.length - 1} onClick={() => onNavigate?.(i)} />
      ))}
      {badge ? <span class="ap-crumbs__badge">{badge}</span> : null}
    </nav>
  );
}
