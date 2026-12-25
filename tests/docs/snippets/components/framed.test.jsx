import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Framed } from "../../../../docs/snippets/components/framed.jsx";

const BACKGROUND = "[style*='background-image']";
const CUT_CORNER = /at (\S+ \S+), transparent (\w+)/g;

function cutCorners(mask) {
  const cuts = [...mask.matchAll(CUT_CORNER)];
  return cuts.map(([, position, radius]) => `${position} ${radius}`);
}

describe("Framed", () => {
  it("should show only the image without a link or background", () => {
    const { container } = render(<Framed image="/image.png" />);
    const image = screen.getByAltText("Framed content");
    expect(image.getAttribute("src")).toBe("/image.png");
    expect(screen.queryByRole("link")).toBeNull();
    expect(container.querySelector(BACKGROUND)).toBeNull();
  });

  it("should link the image", () => {
    render(<Framed image="/image.png" link="/agent" alt="Agent" />);
    const link = screen.getByAltText("Agent").closest("a");
    expect(link.getAttribute("href")).toBe("/agent");
  });

  it.each([
    ["28px 0", "9px", []],
    ["28px 40px 0 0", "9px", ["0% 100% 9px"]],
    ["0 0 28px", "9px", ["0% 0% 9px", "100% 0% 9px"]],
    ["0 28px 0 0", "1px 2px 3px 4px", ["0% 0% 1px", "0% 100% 4px"]],
    ["0 0 0 28px", "1px 2px 3px", ["100% 0% 2px", "100% 100% 3px"]],
  ])("should cut the background for %s, %s", (borderWidth, radius, corners) => {
    const props = { background: "/background.png", borderWidth };
    const { container } = render(<Framed {...props} outerRadius={radius} />);
    const { style } = container.querySelector(BACKGROUND);
    expect(style.backgroundImage).toContain("/background.png");
    expect(cutCorners(style.maskImage)).toEqual(corners);
  });
});
