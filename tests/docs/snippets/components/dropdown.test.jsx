import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import * as api from "../../../../docs/snippets/components/api-dropdown.jsx";
import {
  Dropdown,
  DropdownGroup,
  DropdownItem,
} from "../../../../docs/snippets/components/dropdown.jsx";

describe("DropdownGroup", () => {
  it.each([
    [["One"], 0],
    [["One", "Two", "Three"], 2],
  ])("should divide the items %j", (names, dividers) => {
    const items = names.map((name) => (
      <DropdownItem key={name}>{name}</DropdownItem>
    ));
    const { container } = render(<DropdownGroup>{items}</DropdownGroup>);
    expect(screen.getAllByText(/One|Two|Three/)).toHaveLength(names.length);
    expect(container.querySelectorAll(".border-t")).toHaveLength(dividers);
  });

  it("should accept a single item", () => {
    render(<DropdownGroup>One</DropdownGroup>);
    expect(screen.queryByText("One")).not.toBeNull();
  });
});

describe.each([
  ["api-dropdown", api.Dropdown],
  ["dropdown", Dropdown],
])("Dropdown from %s", (_name, Component) => {
  it("should show and hide its content when clicked", () => {
    render(<Component title="Agent">Details</Component>);
    const button = screen.getByRole("button", { name: "Agent" });
    expect(button.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Details")).toBeNull();

    fireEvent.click(button);
    expect(button.getAttribute("aria-expanded")).toBe("true");
    expect(screen.queryByText("Details")).not.toBeNull();

    fireEvent.click(button);
    expect(screen.queryByText("Details")).toBeNull();
  });

  it("should start open with defaultOpen", () => {
    const props = { title: "Agent", defaultOpen: true };
    render(<Component {...props}>Details</Component>);
    expect(screen.queryByText("Details")).not.toBeNull();
  });
});
