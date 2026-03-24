# Here's a comprehensive README file for your Go banner printer program:

```markdown
# ASCII Art Banner Printer

A Go program that converts text into ASCII art banners using different font styles.

## Description

This program takes a string input and displays it as ASCII art using one of three available banner styles. Each character is represented by a 9-row tall ASCII art representation, creating visually appealing text output in the terminal.

## Features

- Convert any text string to ASCII art banners
- Support for multiple banner styles:
  - **standard** - Regular ASCII art style
  - **thinkertoy** - A unique stylized font
  - **shadow** - Shadow effect style
- Handle newline characters (`\n`) for multi-line output
- Input validation and error handling
- Support for all printable ASCII characters (32-126)

## Usage

### Basic Usage
```bash
go run . "your text here"
```

## With Specific Banner Style

```bash
go run . "your text here" standard
go run . "your text here" thinkertoy
go run . "your text here" shadow
```

## Example : Multi-line with newline

```bash
go run . "Hello\nWorld"
```

Output (prints Hello and World on separate lines in banner format)

## Installation

1. Ensure you have Go installed on your system (version 1.16 or later)
2. Clone or download the program files
3. Make sure the banner files are in the same directory:
   - `standard.txt`
   - `thinkertoy.txt`
   - `shadow.txt`

## Banner File Format

Each banner file should contain ASCII art representations for characters 32-126 (space to tilde). Each character occupies 9 lines in the file, with all characters concatenated sequentially.

The first character (space, ASCII 32) occupies lines 1-9, the second character (ASCII 33) occupies lines 10-18, and so on.

## How It Works

1. **Input Validation**: The program validates command-line arguments and ensures a valid banner style is selected.

2. **Input Processing**: The input string is split by `\n` to handle multi-line input.

3. **Banner Loading**: The selected banner file is read and split into lines.

4. **Art Generation**: For each line of text:
   - Each character is processed individually
   - The program extracts the appropriate 9 lines from the banner file for each character
   - Characters are printed side-by-side to form the complete line
   - Empty lines create a blank line in the output

## Error Handling

The program handles various error scenarios:

- **Invalid number of arguments**: Displays correct usage format
- **Invalid banner style**: Shows error message with valid options
- **Missing banner files**: Prints error if banner file cannot be read

### Error Messages

```bash
# Too few or too many arguments
Usage: go run . [string]
OR
Usage: go run . [string] standard/thinkertoy/shadow

# Invalid banner style
the banner you gave "invalid" is not among valid banners standard/thinkertoy/shadow

# Missing banner file
Error: Error reading file open standard.txt: no such file or directory
```

## Limitations

- Only supports printable ASCII characters (ASCII 32-126)
- Banner files must be properly formatted with exactly 9 lines per character
- Input with unsupported characters may produce unexpected output

## Technical Details

- **Go Version**: 1.16 or higher
- **Dependencies**: Only standard library packages
- **Character Calculation**: `(ascii-32)*9+row` calculates the index in the banner file for each character row

## Testing

Test the program with various inputs:

```bash
# Test single word
go run . "Hello"

# Test with spaces
go run . "Hello World"

# Test multi-line
go run . "Hello\nWorld"

# Test different banners
go run . "Hello" shadow
go run . "Hello" thinkertoy

# Test error cases
go run .
go run . "Hello" invalid
```

## Contributing

Feel free to submit issues and enhancement requests!

## License

This project is open source and available under the MIT License.

## This README provides

- Clear usage instructions with examples
- Explanation of how the program works
- Error handling information
- Installation requirements
- Testing suggestions
- Technical details for developers

You can customize it further based on your specific needs!
