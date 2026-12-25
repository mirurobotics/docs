import "../../docs/command-highlight.js";

import { render, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";

const KINDS = {
  "#1F2328 #D4D4D4": "plain",
  "#953800 #DCDCAA": "command",
  "#0550AE #DCDCAA": "cmdlet",
  "#0A3069 #CE9178": "argument",
  "#0550AE #569CD6": "option",
  "#1F2328 #9CDCFE": "variable",
  "#CF222E #D7BA7D": "continuation",
};

function codeBlock(language, lines) {
  const spans = lines.map((line) => `<span class="line">${line}</span>`);
  return `<code language="${language}">${spans.join("\n")}</code>`;
}

async function highlight(language, ...lines) {
  const lastBlock = codeBlock("shellscript", ["last"]);
  const html = { __html: codeBlock(language, lines) + lastBlock };
  const { container } = render(<pre dangerouslySetInnerHTML={html} />);
  const rendered = [...container.querySelectorAll(".line")];
  const lastLine = rendered.pop();
  await waitFor(() => expect(lastLine.dataset.highlighted).toBe("true"));
  return rendered;
}

function tokensOf(line) {
  return [...line.children]
    .filter((span) => span.textContent.trim() !== "")
    .map((span) => {
      const dark = span.style.getPropertyValue("--shiki-dark");
      const kind = KINDS[`${span.style.color} ${dark}`];
      return `${kind}:${span.textContent.trim()}`;
    })
    .join(" ");
}

describe("command-highlight", () => {
  it.each([
    ["shellscript", "aws s3 --json", "command:aws argument:s3 option:--json"],
    ["shellscript", "miru-agent -v", "command:miru-agent option:-v"],
    ["shellscript", "cat ${DIR}/a", "command:cat variable:${DIR} argument:/a"],
    ["shellscript", 'a "$B"', 'command:a argument:" variable:$B argument:"'],
    ["shellscript", "aws '$A'", "command:aws argument:'$A'"],
    ["shellscript", "aws | Out-Null", "command:aws plain:| command:Out-Null"],
    ["powershell", "aws | Out-Null", "command:aws plain:| cmdlet:Out-Null"],
    ["powershell", "$id = aws", "variable:$id plain:= command:aws"],
    ["powershell", "aws $env:TEMP", "command:aws variable:$env:TEMP"],
  ])("should color a %s line: %s", async (language, text, tokens) => {
    const [line] = await highlight(language, text);
    expect(line.textContent).toBe(text);
    expect(tokensOf(line)).toBe(tokens);
  });

  it.each([
    ["shellscript", "aws s3 \\", "command:aws argument:s3 continuation:\\"],
    ["powershell", "aws s3 `", "command:aws argument:s3 continuation:`"],
  ])("should color a continued %s command", async (language, text, tokens) => {
    const lines = await highlight(language, text, "  --json");
    expect(lines.map(tokensOf)).toEqual([tokens, "option:--json"]);
  });

  it("should not continue a command past a semicolon", async () => {
    const [, line] = await highlight("shellscript", "aws s3 ; \\", "  --json");
    expect(tokensOf(line)).toBe("");
  });

  it("should leave the output below a prompt uncolored", async () => {
    const lines = await highlight("shellscript", "$ aws s3", "bucket list");
    const tokens = "command:$ argument:aws argument:s3";
    expect(lines.map(tokensOf)).toEqual([tokens, ""]);
  });

  it.each([
    ["powershell", "Get-Item miru.yaml"],
    ["powershell", "$item = Get-Item miru.yaml"],
    ["powershell", "return miru"],
    ["json", "miru whoami"],
    ["shellscript", '<span style="--shiki-dark: #dcdcaa">miru</span>'],
  ])("should leave a %s line to Mintlify: %s", async (language, html) => {
    const [line] = await highlight(language, html);
    expect(line.innerHTML).toBe(html);
  });

  it("should keep highlighted lines when the page changes", async () => {
    const [line] = await highlight("powershell", "miru whoami");
    const token = line.firstChild;
    await highlight("powershell", "miru login");
    expect(line.firstChild).toBe(token);
  });
});
