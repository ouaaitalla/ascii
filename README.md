
# ASCII Art Color (Go)

## Description

This project is a Go program that converts a given string into **ASCII Art** using a standard banner file (`standard.txt`).
It also supports **coloring the output**, either entirely or partially, using:

* Standard ANSI colors (red, green, blue, etc.)
* RGB colors in the format `rgb(r,g,b)`

The program is designed to work from the command line and handles multiline input.

---

## Features

* Convert text into ASCII Art
* Support for multiline input using `\n`
* Colorize:

  * The whole string
  * Only a specific substring
* Supported colors:

  * ANSI standard colors
  * 24-bit RGB colors
* Proper handling of empty lines and edge cases
* Error handling for unsupported characters

---

## Project Structure

```
.
├── main.go        // Entry point, argument parsing, file reading
├── color.go       // Color validation and ANSI/RGB conversion
├── utilities.go       // ASCII art building logic
├── standard.txt   // ASCII banner font
├── go.mod         // 
└── README.md
```

---

## Usage

```bash
go run . [OPTION] [SUBSTRING] "STRING"
```

### Basic usage (no color)

```bash
go run . "Hello"
```

### Color the entire string

```bash
go run . --color=red "Hello"
```

### Color only a substring

```bash
go run . --color=blue Hello "Hello World"
```

### Using RGB colors

```bash
go run . --color=rgb(255,0,0) test "this is a test"
```

---

## Supported Colors

### ANSI Colors

* black
* red
* green
* yellow
* blue
* magenta
* cyan
* white

### RGB Colors

Format:

```text
rgb(r,g,b)
```

Where:

* `r`, `g`, `b` are integers between `0` and `255`

Example:

```bash
--color=rgb(128,0,255)
```

---

## Multiline Input

You can use `\n` inside the string to generate multiple lines:

```bash
go run . --color=green "Hello\nWorld"
```

---

## Limitations

* Only printable ASCII characters are supported (ASCII 32 to 126)
* Non-ASCII or non-printable characters will result in an error
* The banner file must be named `standard.txt` and located in the project root

---

## Error Handling

The program will display an error message if:

* The number of arguments is invalid
* The color format is incorrect
* The input contains unsupported characters
* The banner file cannot be read

---

## Example Output

```text
 _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \  
| | | | |  __/ | | | | | (_) | 
|_| |_|  \___| |_| |_|  \___/  
                               
                               
```
(Colors will appear in the terminal if supported)
---

## Author

#### * **taha hakkou**
#### * **Oualid Aitalla**
#### * **mohammed sarar**

