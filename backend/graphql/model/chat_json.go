package model

import (
	"encoding/json"
	"fmt"
	"io"
)

// JSON represents a JSON array scalar (chat message parts).
type JSON []any

func (j JSON) MarshalGQL(w io.Writer) {
	if err := json.NewEncoder(w).Encode([]any(j)); err != nil {
		panic(err)
	}
}

func (j *JSON) UnmarshalGQL(v any) error {
	values, ok := v.([]any)
	if !ok {
		return fmt.Errorf("JSON must be an array")
	}
	*j = JSON(values)
	return nil
}
