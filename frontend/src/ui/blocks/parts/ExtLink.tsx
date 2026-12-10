import type { ComponentChildren, JSX } from "preact";
import { t } from "../../../i18n";

export interface ExtLinkProps {
  /** The address; only http and https are drawn as a link. */
  href: string;
  /** Opens the address in the default browser (the place's openLink). */
  openLink: (url: string) => void;
  /** The link's words. */
  children: ComponentChildren;
}

/** Whether an address may be a link of an extension's: http or https only. */
export const isWebLink = (href: string): boolean => /^https?:\/\//i.test(href);

/**
 * A link of an extension's text or fields: the address on hover, a click or
 * a middle click opens it in the default browser, never in the app's window;
 * another scheme is its words alone.
 */
export function ExtLink({ href, openLink, children }: ExtLinkProps): JSX.Element {
  if (!isWebLink(href)) return <>{children}</>;
  const open = (event: MouseEvent): void => {
    event.preventDefault();
    openLink(href);
  };
  return (
    <a
      href={href}
      title={t("ext.link.title", { url: href })}
      onClick={open}
      onAuxClick={(event) => {
        if (event.button === 1) open(event);
      }}
    >
      {children}
    </a>
  );
}
