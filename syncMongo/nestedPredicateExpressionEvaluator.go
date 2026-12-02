package syncmongo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
)

type Evaluator interface {
	Evaluate(document []byte, predicate []byte) (bool, error)
}

type evaluator struct{}

func NewEvaluator() Evaluator {
	return &evaluator{}
}

func (e *evaluator) Evaluate(
	document []byte,
	predicate []byte,
) (bool, error) {
	// Decode the document while preserving JSON numbers.
	var decoded any
	if err := decodeJSON(document, &decoded); err != nil {
		return false, fmt.Errorf("invalid document: %w", err)
	}

	doc, ok := decoded.(map[string]any)
	if !ok {
		return false, errors.New("document must be a JSON object")
	}

	// Validate and evaluate the predicate recursively.
	return evaluateExpression(predicate, doc)
}

func decodeJSON(data []byte, dst any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	// Reject additional JSON values after the first one.
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return errors.New("multiple JSON values")
	}

	return nil
}

func evaluateExpression(
	raw json.RawMessage,
	doc map[string]any,
) (bool, error) {
	var expr map[string]json.RawMessage

	if err := json.Unmarshal(raw, &expr); err != nil {
		return false, fmt.Errorf("invalid expression: %w", err)
	}

	if expr == nil {
		return false, errors.New("expression must be a JSON object")
	}

	var op string
	if err := json.Unmarshal(expr["operator"], &op); err != nil || op == "" {
		return false, errors.New("missing or invalid operator")
	}

	switch op {
	case "AND", "OR", "NOT":
		return evaluateLogical(op, expr, doc)

	case "EQ", "NE", "GT", "GTE", "LT", "LTE":
		return evaluateComparison(op, expr, doc)

	default:
		return false, fmt.Errorf("unsupported operator: %s", op)
	}
}

func evaluateLogical(
	op string,
	expr map[string]json.RawMessage,
	doc map[string]any,
) (bool, error) {
	var conditions []json.RawMessage

	rawConditions, exists := expr["conditions"]
	if !exists {
		return false, errors.New("logical expression requires conditions")
	}

	if err := json.Unmarshal(rawConditions, &conditions); err != nil {
		return false, errors.New("conditions must be an array")
	}

	if len(conditions) == 0 {
		return false, errors.New("logical expression cannot be empty")
	}

	if op == "NOT" && len(conditions) != 1 {
		return false, errors.New("NOT requires exactly one condition")
	}

	if op == "NOT" {
		value, err := evaluateExpression(conditions[0], doc)
		if err != nil {
			return false, err
		}
		return !value, nil
	}

	// Evaluate every child so malformed nested expressions are reported
	// even if the logical result could already be determined.
	result := op == "AND"

	for _, condition := range conditions {
		value, err := evaluateExpression(condition, doc)
		if err != nil {
			return false, err
		}

		if op == "AND" && !value {
			result = false
		}

		if op == "OR" && value {
			result = true
		}
	}

	return result, nil
}

func evaluateComparison(
	op string,
	expr map[string]json.RawMessage,
	doc map[string]any,
) (bool, error) {
	var field string

	if err := json.Unmarshal(expr["field"], &field); err != nil || field == "" {
		return false, errors.New("comparison requires a field")
	}

	rawValue, exists := expr["value"]
	if !exists {
		return false, errors.New("comparison requires a value")
	}

	var expected any
	if err := decodeJSON(rawValue, &expected); err != nil {
		return false, fmt.Errorf("invalid comparison value: %w", err)
	}

	actual, exists := doc[field]

	// Defined semantics: a missing field makes every comparison false,
	// including NE. A present field containing null is different.
	if !exists {
		return false, nil
	}

	switch op {
	case "EQ":
		return equalJSON(actual, expected)

	case "NE":
		equal, err := equalJSON(actual, expected)
		return !equal, err

	case "GT", "GTE", "LT", "LTE":
		cmp, err := compareJSON(actual, expected)
		if err != nil {
			return false, err
		}

		switch op {
		case "GT":
			return cmp > 0, nil
		case "GTE":
			return cmp >= 0, nil
		case "LT":
			return cmp < 0, nil
		case "LTE":
			return cmp <= 0, nil
		}
	}

	return false, fmt.Errorf("unsupported operator: %s", op)
}

func equalJSON(a, b any) (bool, error) {
	// JSON numbers such as 1 and 1.0 are compared numerically.
	if aNum, ok := a.(json.Number); ok {
		bNum, ok := b.(json.Number)
		if !ok {
			return false, nil
		}

		aFloat, err := strconv.ParseFloat(string(aNum), 64)
		if err != nil {
			return false, err
		}

		bFloat, err := strconv.ParseFloat(string(bNum), 64)
		if err != nil {
			return false, err
		}

		return aFloat == bFloat, nil
	}

	// Different JSON types, such as string and boolean, are not equal.
	return reflect.DeepEqual(a, b), nil
}

// compareJSON returns -1, 0, or 1.
// Relational comparisons support numbers and strings.
func compareJSON(a, b any) (int, error) {
	if aNum, ok := a.(json.Number); ok {
		bNum, ok := b.(json.Number)
		if !ok {
			return 0, errors.New("cannot compare a number with a different type")
		}

		aFloat, err := strconv.ParseFloat(string(aNum), 64)
		if err != nil {
			return 0, err
		}

		bFloat, err := strconv.ParseFloat(string(bNum), 64)
		if err != nil {
			return 0, err
		}

		if aFloat < bFloat {
			return -1, nil
		}
		if aFloat > bFloat {
			return 1, nil
		}
		return 0, nil
	}

	aString, ok := a.(string)
	if ok {
		bString, ok := b.(string)
		if !ok {
			return 0, errors.New("cannot compare a string with a different type")
		}

		if aString < bString {
			return -1, nil
		}
		if aString > bString {
			return 1, nil
		}
		return 0, nil
	}

	return 0, errors.New("relational comparisons require numbers or strings")
}
