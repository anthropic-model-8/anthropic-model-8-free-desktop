package main

import (
	"encoding/json"
	"flag"
	"fmt"

	"github.com/anthropic-eval-tools/model8-guard/internal/safety"
)

func main() {
	task := flag.String("task", "general-code-review", "evaluation task class")
	day := flag.Int("day", 5, "current day in 14-day pilot speed-limit window")
	flag.Parse()

	decision := safety.Evaluate(*task, *day)
	out, _ := json.MarshalIndent(decision, "", "  ")
	fmt.Println(string(out))
}
