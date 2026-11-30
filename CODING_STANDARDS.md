# Coding standards

Judgement rules for review. Mechanical rules live in `scripts/check`.

## Tests

- **Tests drive the public surface and assert observables.** A Remote test sends the model the messages a terminal would (keys, mouse presses, window sizes, sync ticks) and asserts the fake audio port's state and the rendered view. A Command test runs `commands.Run` and asserts stdout, stderr and the exit code. Export an identifier only for production callers; a helper a test wants stays unexported and is tested through the behaviour that uses it.
- **Taps come from the layout.** Place a test's press at coordinates taken from the layout's rects, so a layout change moves the tap with it instead of breaking the test.
- **Code that must agree is pinned together.** When two pieces of code must match (where a tap lands on the Volume bar and where the bar's fill ends; a Command's wording and the README), one test checks both sides. A reviewer treats "these agree" as a claim to find the test for, and reports it as a gap when no test pins it.

## Words

- Identifiers use the `GLOSSARY.md` terms, and the words listed under "Avoid" there stay out of code as well as user-facing text.
