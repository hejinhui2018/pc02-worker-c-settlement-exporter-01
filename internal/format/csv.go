package format

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"wogo.local/settlementexporter/internal/model"
)

func AmountString(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

func EncodeRows(rows []model.Row) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"offset", "account_id", "kind", "amount", "note"}); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if err := w.Write([]string{
			strconv.FormatInt(row.Offset, 10),
			row.AccountID,
			row.Kind,
			row.Amount,
			row.Note,
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DecodeAmountString(s string) (int64, error) {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = strings.TrimPrefix(s, "-")
	}
	var whole, frac int64
	n, err := fmt.Sscanf(s, "%d.%d", &whole, &frac)
	if err != nil || n != 2 {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	cents := whole*100 + frac
	if neg {
		cents = -cents
	}
	return cents, nil
}
