# DVN / Layman — writing in plain English

Layman is meant to read like **instructions you would say out loud**, not like Java or Python. Several phrasings work; this guide lists the ones that are easiest for non-programmers.

## Design principle

| Reads well to a layperson | Feels like “programming” |
|---------------------------|---------------------------|
| `set score to 10` | `let score be 10` |
| `how to greet with name` | `to greet using name` |
| `give back 1` | `return 1` |
| `finish` / `otherwise` | `end` / `else` |
| `execute factorial with 5` | `do factorial using 5` |

**Both sides work in the compiler.** For teaching and README examples, prefer the **left column**.

## Variables

```dvn
set score to 10
keep pi as 3.14

ask "What is your name? " as name
say "Hello, " plus name
```

`let x be …` is valid but sounds formal; `set x to …` matches everyday English (“set the score to ten”).

## Functions

```dvn
how to factorial with n
    if n is equal to 0 then
        give back 1
    otherwise
        set prev to n minus 1
        set result to execute factorial with prev
        give back n times result
    finish
finish

set answer to execute factorial with 5
say "The factorial of 5 is " plus answer
```

Shorter forms (`to … using …`, `return`, `do … using …`, `end`) are fine for experienced users.

## Control flow

```dvn
if age is greater than 18 then
    say "You may enter."
otherwise
    say "Not yet."
finish

repeat while counter is less than 10
    increase counter by 1
end
```

`if … then … else … end` and `otherwise` / `finish` are intentional — they mirror spoken English.

## Output and input

```dvn
say "Hello, world!"
ask "How old are you? " as age
```

## Collections and data

```dvn
set items to a list containing 1, 2, 3
set user to an object where name is "Alex" and role is "admin"
```

## Strings with variables

Put **only a simple name or expression** inside braces to insert a value:

```dvn
set i to 3
say "Row {i}: done"
```

JSON or literal `{` `}` in text: either avoid braces, or escape them as `{{` and `}}`:

```dvn
set payload to "{\"ok\": true}"
```

## Modules

```dvn
use everything from "helpers.dvn"
```

## Comments

```dvn
note: Explains the next step in plain language
```

## What is already very “Layman”

These read naturally without training:

- `say`, `ask`, `plus`, `minus`, `times`, `divided by`
- `is equal to`, `is greater than`, `what remains from` (modulo)
- `repeat while`, `increase x by 1`
- `try` / `on error as`, `verify that` / `ensure`
- `fetch from … into …`, `pause for 3 seconds`

See [READABILITY.md](READABILITY.md) for a full readability review and roadmap.
