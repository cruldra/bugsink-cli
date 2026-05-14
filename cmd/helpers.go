package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func parseID(s string) (int, error) {
	return strconv.Atoi(s)
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "JSON 序列化失败: %v\n", err)
	}
}
