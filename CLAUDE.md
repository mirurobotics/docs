# Writing docs

## How much detail to include

Be exact about what developers write code against: CLI commands, API fields, SDKs, file formats, limits and errors.

For the dashboard, say what the feature is for, where to start, and what the reader can't see on screen: prerequisites, limits, consequences, permissions and anything irreversible. Leave out what the dashboard shows, asks for or prevents by itself.

Test: if the reader would find out just by clicking, cut it. For example, write "click **Deploy**" and stop there. The dashboard asks for the device name when it's needed, so don't explain that, or that **Skip deploy confirmation** turns it off.

## Links and bold

Links and bold help only while they stand out. Repeated or decorative ones hide the few that matter.

Link a page once, where the reader first needs it, and use plain text after that. This covers dashboard pages too: link the Releases page in the first step that opens it, then write "On the Releases page". Count the links that imported snippets add. Link again only when a reader who jumps to a later section would be stuck without it, such as a step that depends on another guide, or when the new link goes to a different section they need for that step. Leave a passing mention plain: in "Its Overview tab shows its Git commit and file rules", nothing needs a link.

Bold a tab, button, field or section name the reader has to find on screen, the first time it appears on the page. Also bold a term where it's defined, and the label that starts a list item. Don't bold for emphasis, and don't bold code or symbols such as `expand` or (...).

## Paragraphs

Give each paragraph one point. More than two or three sentences is usually too much, so split where the subject changes, such as between what a setting does and what happens when it fails.

This is a guideline, not a limit, so judge by reading. Three short sentences on one point are fine, and one or two long ones can be too much. Don't chop a passage that reads well into a run of one-sentence paragraphs.

Cut filler but keep the facts. Try splitting first, and use a list only for content that really is one, such as parallel cases, conditions or steps.

## Choosing screenshots

Add a screenshot only when it helps the reader more than the text does, such as showing where to find a button or menu. Once the reader has opened a dialog and the remaining steps are simple, describe them in text instead.

Frame a screenshot tightly around what the step is about, so it takes up little vertical space on the page. An image is scaled to the page width, so a small dialog cropped to its edges looks oversized. If it can't be framed well, leave it out.
