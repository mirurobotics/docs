import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import * as endpoint from "../../../../docs/snippets/components/endpoint.jsx";
import * as fields from "../../../../docs/snippets/components/field-badges.jsx";
import * as requirements from "../../../../docs/snippets/components/requirement-badges.jsx";
import * as roles from "../../../../docs/snippets/components/role-badges.jsx";
import * as support from "../../../../docs/snippets/components/support.jsx";

const ROLE_BADGES = [
  ["owner", roles.OwnerBadge, /must be the owner/, "md"],
  ["member", roles.MemberBadge, /every workspace member/i, "md"],
  ["admin", roles.AdminBadge, /administrators/, "md"],
  ["group manager", roles.GroupManagerBadge, /managers of a group/, "md"],
  ["publisher", roles.PublisherBadge, /publisher role/, "md"],
  ["provisioner", roles.ProvisionerBadge, /provisioner role/, "md"],
  ["operator", roles.OperatorBadge, /operator role/, "md"],
  ["viewer", roles.ViewerBadge, /viewer role/, "md"],
];
const BADGES = [
  ...ROLE_BADGES,
  ["nullable", fields.NullableBadge, /does not need to be set/, "sm"],
  ["editable", fields.EditableBadge, /can be directly modified/, "sm"],
  ["mutable", fields.MutableBadge, /automatically updated/, "sm"],
  ["immutable", fields.ImmutableBadge, /cannot be modified$/, "sm"],
  ["Required", requirements.RequiredBadge, /^Required when/, "sm"],
  ["optional", requirements.OptionalBadge, /^Optional when/, "sm"],
  ["Supported", support.SupportedBadge, /^Actively maintained/, "sm"],
  ["Deprecated", support.DeprecatedBadge, /no longer receiving/, "sm"],
  ["End of life", support.EndOfLifeBadge, /^No longer supported/, "sm"],
];

describe("badges", () => {
  it.each(BADGES)("should explain %s", (label, Component, tip, size) => {
    const { rerender } = render(<Component />);
    const badge = within(screen.getByTitle(tip)).getByText(label);
    expect(badge.dataset.size).toBe(size);

    rerender(<Component size="lg" />);
    expect(screen.getByText(label).dataset.size).toBe("lg");
  });

  it.each(ROLE_BADGES)("should link %s to the roles", (_label, Component) => {
    render(<Component />);
    const link = screen.getByRole("link", { name: "Workspace roles" });
    expect(link.getAttribute("href")).toBe("/admin/users/access-control");
  });

  it("should give each HTTP method its own color", () => {
    const colors = Object.entries(endpoint).map(([name, Component]) => {
      render(<Component />);
      return screen.getByText(name).dataset.color;
    });
    expect(new Set(colors).size).toBe(5);
  });
});
