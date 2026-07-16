package main

import (
    "fmt"
    "os"
    "strings"
)

func help() {
  fmt.Println("Usage:")
  fmt.Println(" b64 -f <input_file> -o <output_file>\n")
  fmt.Println("Options:")
  fmt.Println(" -f     Encoded file")
  fmt.Println(" -o     Output decoded file")
}

func load_commands() map[string]string {
    commands := make(map[string]string)
    for idx, item := range os.Args {
      if strings.HasPrefix(item, "-") {
        if idx < len(os.Args)-1 {
          commands[item] = os.Args[idx + 1]
        }
      }
    }
    return commands
}

func main() {
    commands := load_commands()

    inputFilePath, input_ok := commands["-f"]
    outputFilePath, output_ok := commands["-o"]
   
    if input_ok && output_ok {
      var s Secret
      s.Read(inputFilePath)
      s.Write(outputFilePath)
      return
    }

    help()
}

