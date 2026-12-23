package app

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Binary struct {
	Kind string `json:"kind"`
	Size int    `json:"size"`
}

func toCell(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case string:
		return x
	case []byte:
		return Binary{Kind: "binary", Size: len(x)}
	case time.Time:
		return x.Format(time.RFC3339Nano)
	case [16]byte:
		return fmt.Sprintf("%x-%x-%x-%x-%x", x[0:4], x[4:6], x[6:8], x[8:10], x[10:16])
	case driver.Valuer:
		val, err := x.Value()
		if err != nil {
			return fmt.Sprint(x)
		}
		return toCell(val)
	case map[string]any, []any:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(b)
	default:
		return fmt.Sprint(x)
	}
}
