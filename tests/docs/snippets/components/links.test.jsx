import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import {
  DeviceApiLink,
  DeviceApiReleaseLinks,
  PlatformApiReleaseLinks,
} from "../../../../docs/snippets/components/api-links.jsx";
import { CardNewTab } from "../../../../docs/snippets/components/card.jsx";
import { CliBadge } from "../../../../docs/snippets/components/cli-link.jsx";
import { LinkNewTab } from "../../../../docs/snippets/components/link.jsx";
import * as platform from "../../../../docs/snippets/components/platform-api-link.jsx";

const ENDPOINT = { endpoint: "a/get" };
const NEW_TAB = { ...ENDPOINT, newTab: true };
const DEVICE_API = /^\/references\/device-api\/latest\/endpoints\/a\/get$/;
const PLATFORM_API = /^\/references\/platform-api\/[\d-]+\/endpoints\/a\/get$/;

describe("links", () => {
  it.each([
    ["LinkNewTab", LinkNewTab, { href: "/a" }, /^\/a$/],
    ["CardNewTab", CardNewTab, { href: "/a" }, /^\/a$/],
    ["DeviceApiLink", DeviceApiLink, NEW_TAB, DEVICE_API],
    ["PlatformApiLink", platform.PlatformApiLink, NEW_TAB, PLATFORM_API],
    ["PlatformApiBadge", platform.PlatformApiBadge, ENDPOINT, PLATFORM_API],
    ["CliBadge", CliBadge, { command: "a" }, /^\/references\/cli\/a$/],
  ])("should open %s in a new tab", (_name, Component, props, href) => {
    render(<Component {...props}>Docs</Component>);
    const link = screen.getByRole("link");
    expect(link.getAttribute("href")).toMatch(href);
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toBe("noopener noreferrer");
  });

  it.each([
    ["DeviceApiLink", DeviceApiLink, DEVICE_API],
    ["PlatformApiLink", platform.PlatformApiLink, PLATFORM_API],
  ])("should open %s in the same tab", (_name, Component, href) => {
    render(<Component endpoint="a/get">Docs</Component>);
    const link = screen.getByRole("link", { name: "Docs" });
    expect(link.getAttribute("href")).toMatch(href);
    expect(link.getAttribute("target")).toBeNull();
  });

  it.each([
    ["CLI", CliBadge],
    ["Platform API", platform.PlatformApiBadge],
  ])("should label a badge %s by default", (label, Component) => {
    const { rerender } = render(<Component />);
    expect(screen.queryByRole("link", { name: label })).not.toBeNull();

    rerender(<Component label="Get" />);
    expect(screen.queryByRole("link", { name: "Get" })).not.toBeNull();
  });

  it.each([
    ["device", DeviceApiReleaseLinks, "v0.3.0", "v0.3.0"],
    ["platform", PlatformApiReleaseLinks, "2026-11-16.name", "2026-11-16"],
  ])("should link a %s API release", (api, Component, version, path) => {
    render(<Component version={version} />);
    const reference = screen.getByRole("link", { name: version });
    const spec = screen.getByRole("link", { name: "Download YAML" });
    const page = `/references/${api}-api/${path}`;
    expect(reference.getAttribute("href")).toBe(page);
    expect(spec.getAttribute("href")).toMatch(`/openapi/${api}/${path}.yaml`);
  });

  it("should link and badge the same Platform API version", () => {
    render(<platform.PlatformApiLink {...ENDPOINT} />);
    render(<platform.PlatformApiBadge {...ENDPOINT} />);
    const [link, badge] = screen.getAllByRole("link");
    expect(badge.getAttribute("href")).toBe(link.getAttribute("href"));
  });

  it("should leave a card without a link alone", () => {
    render(<CardNewTab>Docs</CardNewTab>);
    expect(screen.getByText("Docs").getAttribute("target")).toBeNull();
  });

  it("should not link an operation the Platform API lacks", () => {
    render(<platform.PlatformUnsupportedBadge />);
    expect(screen.queryByTitle(/does not support/)).not.toBeNull();
    expect(screen.queryByRole("link")).toBeNull();
  });
});
