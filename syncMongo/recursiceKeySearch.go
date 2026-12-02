package syncmongo

import (
	"bytes"
	"encoding/json"
	"errors"
)

func FindValues(jsonData []byte, targetKey string) ([]any, error) {
	if !json.Valid(jsonData) {
		return nil, errors.New("invalid JSON")
	}

	result := make([]any, 0)

	if err := searchJSON(jsonData, targetKey, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func searchJSON(
	raw []byte,
	targetKey string,
	result *[]any,
) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))

	token, err := decoder.Token()
	if err != nil {
		return err
	}

	delim, isContainer := token.(json.Delim)
	if !isContainer {
		return nil
	}

	switch delim {
	case '{':
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}

			key, ok := keyToken.(string)
			if !ok {
				return errors.New("invalid JSON object key")
			}

			var child json.RawMessage
			if err := decoder.Decode(&child); err != nil {
				return err
			}

			if key == targetKey {
				var value any

				valueDecoder := json.NewDecoder(
					bytes.NewReader(child),
				)
				valueDecoder.UseNumber()

				if err := valueDecoder.Decode(&value); err != nil {
					return err
				}

				*result = append(*result, value)
			}
			if err := searchJSON(child, targetKey, result); err != nil {
				return err
			}
		}

		_, err = decoder.Token()
		return err

	case '[':
		for decoder.More() {
			var child json.RawMessage

			if err := decoder.Decode(&child); err != nil {
				return err
			}

			if err := searchJSON(child, targetKey, result); err != nil {
				return err
			}
		}

		_, err = decoder.Token()
		return err

	default:
		return errors.New("unexpected JSON delimiter")
	}
}
