/* global Icon, Tooltip */

/*
 * Mintlify only evaluates the exported bindings in a snippet file, so module-level
 * helpers and constants are not in scope at render time. Each component below must
 * build its own href — when the latest API version changes, bump it in each.
 *
 * Place a badge on its own line directly beneath the section heading. Where a section
 * covers several endpoints, link the primary one and keep the generic label.
 */

/** Links to an endpoint of the latest Platform API version. */
export const PlatformApiLink = ({ endpoint, newTab, children }) => {
  const href = `/references/platform-api/2026-11-16/endpoints/${endpoint}`;
  if (newTab) {
    return (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    );
  }
  return <a href={href}>{children}</a>;
};

/** Marks an operation as available in the Platform API; clears both underlines Mintlify gives a bare link. */
export const PlatformApiBadge = ({ endpoint, label = "Platform API" }) => {
  const href = `/references/platform-api/2026-11-16/endpoints/${endpoint}`;
  return (
    <Tooltip tip="Open the Platform API reference for this operation">
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        style={{ textDecoration: "none", borderBottom: "none" }}
      >
        <span
          className="inline-flex items-center gap-1.5 rounded-lg px-2 py-0.5 text-sm text-[rgb(var(--gray-500))] dark:text-[rgb(var(--gray-400))] hover:bg-[rgb(var(--gray-100))] dark:hover:bg-[rgb(var(--gray-800))] hover:text-[rgb(var(--gray-700))] dark:hover:text-[rgb(var(--gray-200))]"
          style={{ marginLeft: "-0.5rem" }}
        >
          {label} <Icon icon="arrow-up-right" size={13} color="currentColor" />
        </span>
      </a>
    </Tooltip>
  );
};

/** Marks an operation the Platform API lacks; swap it for PlatformApiBadge once an endpoint ships. */
export const PlatformUnsupportedBadge = () => {
  return (
    <Tooltip tip="Platform API does not support this operation">
      <span
        className="inline-flex items-center gap-1.5 rounded-lg px-2 py-0.5 text-sm text-[rgb(var(--gray-500))] dark:text-[rgb(var(--gray-400))]"
        style={{ marginLeft: "-0.5rem", cursor: "default" }}
      >
        <Icon icon="ban" size={13} color="currentColor" /> Platform API
      </span>
    </Tooltip>
  );
};
