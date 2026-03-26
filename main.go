package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"ascii-art-color/flags"
)

var (
	banner_lines []string
	builder      strings.Builder
)

///////////////////////////////////////////////////

type Color struct {
	Code   string
	Substr string
}

var (
	input_, banner string
	colors         []Color
	outputs        []string
)

// func ParseFlag(arg string) {

// }

func Parse(args []string) error {
	flagx := regexp.MustCompile(`^--([a-z]+)=([A-Za-z0-9]+)$`)
	var i int
	for ; i < len(args); i++ {
		if flagx.MatchString(args[i]) {
			fmt.Println(args[i])
			grps := flagx.FindStringSubmatch(args[i])
			key, value := grps[1], grps[2]
			switch key {
			case "color":
				var substr string
				if i < len(args)-3 && !flagx.MatchString(args[i+1]) { // -3 so that it can't take string as substring !
					substr = args[i+1]
					i++
				}
				if !flags.IsValidColor(value) {
					return errors.New("not valid color")
				}
				colors = append(colors, Color{
					Code:   value,
					Substr: substr,
				})
			case "output":
				outputs = append(outputs, value)
			default:
				//
			}
		} else {
			break
		}
	}
	if i != len(args)-2 {
		return errors.New("input or banner not found")
	}
	input_, banner = args[i], args[i+1]
	return nil
}

//////////////////////////////////////////////////////

func main() {
	if err := Parse(os.Args[1:]); err != nil {
		printUsageMessage()
		return
	}

	if input_ == "" {
		return
	}

	var color string
	var substr string
	if len(colors) > 0 {
		color, substr = colors[0].Code, colors[0].Substr
	}
	banner_file := fmt.Sprintf("banners/%s.txt", banner)
	bytes, err := os.ReadFile(banner_file)
	if err != nil {
		fmt.Println("error reading banner file")
		return
	}
	banner_lines = strings.Split(string(bytes), "\n")

	input_ = strings.ReplaceAll(input_, "\\n", "\n")
	substr = strings.ReplaceAll(substr, "\\n", "\n")

	if err := asciiBuilder(input_, substr, color); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Print(builder.String())
}
