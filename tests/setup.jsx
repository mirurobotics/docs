import { cleanup } from "@testing-library/react";
import React from "react";
import { afterEach } from "vitest";

const Badge = ({ color, size, children }) => (
  <span data-color={color} data-size={size}>
    {children}
  </span>
);
const Card = ({ href, children }) => <a href={href}>{children}</a>;
const Icon = ({ icon }) => <i data-icon={icon} />;
const Tooltip = ({ tip, cta, href, children }) => (
  <span title={tip}>
    {children}
    {cta && <a href={href}>{cta}</a>}
  </span>
);

Object.assign(globalThis, { Badge, Card, Icon, React, Tooltip });

afterEach(cleanup);
