# Ascii Art

Renders text as ASCII art with Go, using one of three banner fonts. Standard library only.

Built by Ali Ansary and Fady Wadee together as the 01Coding ascii-art project. The original repository and its commit history sit under Fady Wadee's account on the 01Coding Gitea server.

![Demo: rendering Hello and Go with two banners](docs/demo.gif)

A 17-second recording of the same runs is in [docs/demo.mp4](docs/demo.mp4).


## What it does

- Takes a string on the command line and prints it as large block letters.
- Picks one of three banners: `standard`, `shadow` or `thinkertoy` (standard by default).
- Accepts printable ASCII only (32 to 126); anything else is rejected with the offending character named.
- Understands `\n` inside the string as a line break, so several lines can be rendered in one run.

## Run it

```bash
go run . "Hello"
go run . "Hello" shadow
go run . "Hello" thinkertoy
```

The banner argument is optional and defaults to `standard`.

## Examples

`go run . "Hello"`:

```text
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
```

`go run . "Hi" shadow`:

```text
            
_|    _| _| 
_|    _|    
_|_|_|_| _| 
_|    _| _| 
_|    _| _| 
            
            
```

`go run . "Hi" thinkertoy`:

```text
       
o  o   
|  | o 
O--O   
|  | | 
o  o | 
       
       
```

Two lines with `go run . 'Hi\nThere'`:

```text
 _    _   _  
| |  | | (_) 
| |__| |  _  
|  __  | | | 
| |  | | | | 
|_|  |_| |_| 
             
              _______   _                           
|__   __| | |                          
   | |    | |__     ___   _ __    ___  
   | |    |  _ \   / _ \ | '__|  / _ \ 
   | |    | | | | |  __/ | |    |  __/ 
   |_|    |_| |_|  \___| |_|     \___| 
                                       
                                       
```

## Banners

`standard.txt`, `shadow.txt` and `thinkertoy.txt` each hold 855 lines. Every printable ASCII character from 32 to 126 owns nine of them: a blank separator line followed by eight rows of glyph. The program refuses to run if a banner does not have exactly 855 lines.

## Errors

| Situation | Output |
| :--- | :--- |
| Wrong number of arguments | `Usage: go run . "text" [standard\|shadow\|thinkertoy]` |
| Unknown banner name | `Invalid banner. Use: standard, shadow or thinkertoy` |
| A character outside printable ASCII | `unsupported character: "م"` |
| Banner file missing or unreadable | the file error from the operating system |

All of these exit through `log.Fatal`, so they print to stderr with a non-zero exit status.

## How it works

`main.go` validates the arguments, maps the banner name to a file, loads it, checks the line count, validates the input string, then calls `render` and prints the result.

`Functions.go` holds the four steps:

1. `loadBanner` opens the file and reads it line by line with a `bufio.Scanner`, stripping a trailing `\r` so Windows checkouts work.
2. `getCharLines` maps a rune to its eight glyph rows: the glyph for `c` starts at line `(c-32)*9 + 1`, because each character block in the file is nine lines and printable ASCII starts at 32.
3. `render` replaces literal `\n` with real newlines, splits the text into lines, and for each line writes the same row of every character's glyph side by side. A blank line in the input becomes a blank line in the output. The builder is pre-sized with `result.Grow` to avoid repeated reallocation.
4. `validateInput` rejects runes below 32 or above 126, allowing real newlines through.

## Tests

```bash
go test ./...
```

Four table-driven test functions in `main_test.go`:

- `TestLoadBanner` - the standard banner loads, a missing file returns an error.
- `TestRenderIntegration` - nine inputs (empty, newline only, mixed case, spaces, digits and symbols, brackets, single and multiple `\n`) all produce non-empty output.
- `TestValidateInput` - ASCII text, digits and symbols, escaped newlines and empty input are valid; Arabic text, an emoji and a tab are rejected with the right offending rune.
- `TestGetCharLines` - the glyph for `A` is eight lines long.

They are worth knowing for what they do not check: the render tests assert that output exists rather than comparing it to an expected drawing, so a wrong glyph would still pass. The examples above are the real output, which is the check that matters for this project.

## Project structure

```text
ascii-art/
├── main.go         # argument handling, banner selection, output
├── Functions.go    # banner loading, glyph lookup, rendering, input validation
├── main_test.go    # tests for all four steps
├── standard.txt    # banner: standard
├── shadow.txt      # banner: shadow
├── thinkertoy.txt  # banner: thinkertoy
├── go.mod
└── README.md
```
