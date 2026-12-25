import { describe, expect, it } from "vitest";

const MODULES = import.meta.glob(
  "../../../../docs/snippets/components/*/*.jsx",
  { eager: true },
);
const TOOLTIPS = Object.values(MODULES).flatMap((file) => Object.entries(file));

describe("tooltips", () => {
  it.each(TOOLTIPS)("should give %s a tip and a link", (_name, tooltip) => {
    expect(tooltip).toEqual({
      tip: expect.stringMatching(/\S/),
      cta: "Learn more",
      href: expect.stringMatching(/^\/\S+$/),
    });
  });
});
