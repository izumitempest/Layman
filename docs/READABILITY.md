# Is Layman syntax “English enough”?

**Short answer:** Large parts of the language already read like everyday English. A few “canonical” forms we used in early docs (`let … be`, `to … using`, `return`, `end`) are **correct English but sound more like school grammar or Java**, not like how most people give instructions.

The project goal is the **left-hand style** in [SYNTAX.md](SYNTAX.md): *set*, *how to*, *give back*, *finish*, *execute … with*, *say*, *ask*, *if … then*, *is greater than*, etc.

## Strong (layperson-friendly)

| Construct | Why it works |
|-----------|----------------|
| `say "Hello"` | Direct imperative, like telling someone to speak |
| `ask "Name?" as answer` | Natural question → store answer |
| `set x to 5` | “Set the value to five” |
| `if score is greater than 10 then` | Normal conditional sentence |
| `increase counter by 1` | Plain instruction |
| `repeat while …` | Reads as “keep doing this while …” |
| `what remains from 10 divided by 3` | Describes modulo without symbols |
| `how to bake with oven_temp` | Recipe / procedure language |
| `give back the result` | Clearer than `return` for non-coders |
| `on error as err` | Story-like error handling |

## Mixed (understandable with one explanation)

| Construct | Note |
|-----------|------|
| `let x be 5` | Grammatical but stiff; prefer `set x to 5` |
| `to fn using a and b` | “Using” is fine; “with” is often more natural |
| `do fn using x` | “Call” is never said; `execute fn with x` reads better |
| `end` vs `finish` | Both work; `finish` matches “finish this block” |
| `use everything from "file.dvn"` | Long but explicit; good for imports |

## Harder (need a one-line intro)

| Construct | Teaching tip |
|-----------|----------------|
| `an object where key is value` | “Describe a record in words” |
| `json parsed from text` | “Turn text into structured data” |
| `in the background as task` | “Run this in parallel” |
| `item 2 of my_list` | “Second item” (1-based by design) |

## Not English (by necessity)

- File names (`.dvn`), `note:` comments, commas in lists
- Operators are words (`plus`), which is intentional — avoids `+` and `*`

## Compiler stance

- **No deprecation** of natural English forms (`set`, `how to`, `give back`, `finish`, `execute`, …).
- Shorter aliases (`let`, `return`, `end`, `do`) remain for people who want less typing.
- Strings: only `{name}`-style holes interpolate; JSON `{` `}` stay literal (see `{{` / `}}` in SYNTAX.md).

## Roadmap for readability

1. **Examples and tests** — default to `set` / `how to` / `give back` in docs and `tests/`. **Done** (incl. landing page).
2. **LSP word hints** — hover text in full sentences. **Done**
3. **Error messages** — plain English via `plainerrors/`. **Done**
4. **AST formatter** — `PrettyPrint` when the file parses. **Done**

## Verdict

Layman is **English enough for the stated goal** if we treat **spoken-instruction phrasing** as first-class, not the abbreviated forms. The toolchain already supports both; documentation and samples should lead with the friendly forms.
