package main

import (
	"encoding/json"
	"fmt"
)

func FindValues(jsonData []byte, targetKey string) ([]any, error) {
	var root any

	if err := json.Unmarshal(jsonData, &root); err != nil {
		return nil, err
	}

	var result []any
	search(root, targetKey, &result)

	return result, nil
}

func search(node any, targetKey string, result *[]any) {
	switch value := node.(type) {
	case map[string]any:
		// This node is a JSON object.
		for key, child := range value {
			if key == targetKey {
				// Collect the entire value, even if it's an object or array.
				*result = append(*result, child)
			}

			// Search deeper, regardless of whether the key matched.
			search(child, targetKey, result)
		}

	case []any:
		// This node is a JSON array.
		for _, child := range value {
			search(child, targetKey, result)
		}

	// Strings, numbers, booleans, and nil need no further traversal.
	default:
		return
	}
}

func main() {
	data := []byte(`{
		"name": "Alice",
		"address": {"city": "Delhi"},
		"orders": [
			{"id": 101},
			{"id": 102}
		]
	}`)

	values, err := FindValues(data, "id")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(values) // [101 102]
}
