// upupa_backend/internal/store/query.go
package store

import (
	"fmt"
	"strconv"
	"strings"
)

type ListOptions struct {
	Page    int
	PerPage int
	Sort    string
	Filter  string
}

type PaginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

func DefaultListOptions() ListOptions {
	return ListOptions{
		Page:    1,
		PerPage: 30,
		Sort:    "-created",
		Filter:  "",
	}
}

func (o ListOptions) GetLimitAndOffset() (int, int) {
	page := o.Page
	if page < 1 {
		page = 1
	}

	perPage := o.PerPage
	if perPage < 1 {
		perPage = 30
	} else if perPage > 500 {
		perPage = 500
	}

	limit := perPage
	offset := (page - 1) * perPage

	return limit, offset
}

func (o ListOptions) BuildPaginationMeta(totalItems int) PaginationMeta {
	page := o.Page
	if page < 1 {
		page = 1
	}
	perPage := o.PerPage
	if perPage < 1 {
		perPage = 30
	} else if perPage > 500 {
		perPage = 500
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = totalItems / perPage
		if totalItems%perPage != 0 {
			totalPages++
		}
	}

	return PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

func (o ListOptions) ParseSort() string {
	if strings.TrimSpace(o.Sort) == "" {
		return "created DESC"
	}

	var clauses []string
	parts := strings.Split(o.Sort, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		direction := "ASC"
		field := part

		if strings.HasPrefix(part, "-") {
			direction = "DESC"
			field = strings.TrimPrefix(part, "-")
		} else if strings.HasPrefix(part, "+") {
			field = strings.TrimPrefix(part, "+")
		}

		field = sanitizeIdentifier(field)

		if field != "" {
			var sortCol string
			if field == "id" || field == "created" || field == "updated" || field == "collection_id" {
				sortCol = field
			} else {
				sortCol = fmt.Sprintf("json_extract(data, '$.%s')", field)
			}
			clauses = append(clauses, fmt.Sprintf("%s %s", sortCol, direction))
		}
	}

	if len(clauses) == 0 {
		return "created DESC"
	}

	return strings.Join(clauses, ", ")
}

func columnExprForField(field string) string {
	if field == "id" || field == "created" || field == "updated" || field == "collection_id" {
		return field
	}
	return fmt.Sprintf("json_extract(data, '$.%s')", field)
}

func stripOuterQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) ||
			(strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func parseTypedValue(raw string) interface{} {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == "true" {
		return true
	}
	if lower == "false" {
		return false
	}
	if num, err := strconv.ParseFloat(raw, 64); err == nil {
		return num
	}
	return raw
}

func splitQuotedCSV(input string) []string {
	var items []string
	var buf strings.Builder
	var quoteChar rune
	escaped := false

	for _, r := range input {
		if escaped {
			buf.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			buf.WriteRune(r)
			escaped = true
			continue
		}
		if quoteChar != 0 {
			buf.WriteRune(r)
			if r == quoteChar {
				quoteChar = 0
			}
			continue
		}
		if r == '\'' || r == '"' {
			quoteChar = r
			buf.WriteRune(r)
			continue
		}
		if r == ',' {
			items = append(items, strings.TrimSpace(buf.String()))
			buf.Reset()
			continue
		}
		buf.WriteRune(r)
	}

	if buf.Len() > 0 || len(items) > 0 {
		items = append(items, strings.TrimSpace(buf.String()))
	}
	return items
}

func parseListCondition(cond string, keyword string, sqlOp string) (string, []interface{}, bool, error) {
	lowerCond := strings.ToLower(cond)
	idx := strings.Index(lowerCond, keyword)
	if idx == -1 {
		return "", nil, false, nil
	}

	field := sanitizeIdentifier(strings.TrimSpace(cond[:idx]))
	if field == "" {
		return "", nil, true, fmt.Errorf("نام فیلد در عملگر %s نامعتبر است: %s", strings.TrimSpace(keyword), cond)
	}

	rhs := strings.TrimSpace(cond[idx+len(keyword):])
	if !strings.HasPrefix(rhs, "(") || !strings.HasSuffix(rhs, ")") || len(rhs) < 2 {
		return "", nil, true, fmt.Errorf("مقادیر عملگر %s باید داخل پرانتز باشند: %s", strings.TrimSpace(keyword), cond)
	}

	rawItems := splitQuotedCSV(rhs[1 : len(rhs)-1])
	if len(rawItems) == 0 {
		return "", nil, true, fmt.Errorf("لیست مقادیر عملگر %s خالی است: %s", strings.TrimSpace(keyword), cond)
	}

	placeholders := make([]string, 0, len(rawItems))
	args := make([]interface{}, 0, len(rawItems))
	for _, item := range rawItems {
		val := stripOuterQuotes(item)
		placeholders = append(placeholders, "?")
		args = append(args, parseTypedValue(val))
	}

	sqlClause := fmt.Sprintf("%s %s (%s)", columnExprForField(field), sqlOp, strings.Join(placeholders, ", "))
	return sqlClause, args, true, nil
}

func parseSingleCondition(cond string) (string, []interface{}, error) {
	cond = strings.TrimSpace(cond)
	if cond == "" {
		return "", nil, nil
	}

	if clause, args, matched, err := parseListCondition(cond, " not in ", "NOT IN"); matched {
		return clause, args, err
	}
	if clause, args, matched, err := parseListCondition(cond, " in ", "IN"); matched {
		return clause, args, err
	}

	lowerCond := strings.ToLower(cond)
	if strings.HasSuffix(lowerCond, " is not null") {
		field := sanitizeIdentifier(strings.TrimSpace(cond[:len(cond)-len(" is not null")]))
		if field == "" {
			return "", nil, fmt.Errorf("نام فیلد در عملگر is not null نامعتبر است: %s", cond)
		}
		return fmt.Sprintf("%s IS NOT NULL", columnExprForField(field)), nil, nil
	}
	if strings.HasSuffix(lowerCond, " is null") {
		field := sanitizeIdentifier(strings.TrimSpace(cond[:len(cond)-len(" is null")]))
		if field == "" {
			return "", nil, fmt.Errorf("نام فیلد در عملگر is null نامعتبر است: %s", cond)
		}
		return fmt.Sprintf("%s IS NULL", columnExprForField(field)), nil, nil
	}

	operators := []string{"!=", "!~", ">=", "<=", "=", ">", "<", "~"}
	var op string
	foundOp := false
	for _, candidate := range operators {
		if strings.Contains(cond, candidate) {
			op = candidate
			foundOp = true
			break
		}
	}

	if !foundOp {
		return "", nil, fmt.Errorf("عبارت فیلتر نامعتبر است: %s", cond)
	}

	parts := strings.SplitN(cond, op, 2)
	if len(parts) != 2 {
		return "", nil, fmt.Errorf("ساختار عبارت فیلتر نادرست است: %s", cond)
	}

	field := sanitizeIdentifier(strings.TrimSpace(parts[0]))
	if field == "" {
		return "", nil, fmt.Errorf("نام فیلد نامعتبر است: %s", cond)
	}

	val := stripOuterQuotes(parts[1])
	colExpr := columnExprForField(field)

	switch op {
	case "=":
		return fmt.Sprintf("%s = ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case "!=":
		return fmt.Sprintf("%s != ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case ">":
		return fmt.Sprintf("%s > ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case ">=":
		return fmt.Sprintf("%s >= ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case "<":
		return fmt.Sprintf("%s < ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case "<=":
		return fmt.Sprintf("%s <= ?", colExpr), []interface{}{parseTypedValue(val)}, nil
	case "~":
		return fmt.Sprintf("%s LIKE ?", colExpr), []interface{}{"%" + val + "%"}, nil
	case "!~":
		return fmt.Sprintf("%s NOT LIKE ?", colExpr), []interface{}{"%" + val + "%"}, nil
	default:
		return "", nil, fmt.Errorf("عملگر پشتیبانی‌نشده: %s", op)
	}
}

// ParseFilter supports && (AND) and || (OR) combinations across conditions.
func (o ListOptions) ParseFilter() (string, []interface{}, error) {
	if strings.TrimSpace(o.Filter) == "" {
		return "", nil, nil
	}

	orGroups := strings.Split(o.Filter, "||")
	var orClauses []string
	var allArgs []interface{}

	for _, group := range orGroups {
		group = strings.TrimSpace(group)
		if group == "" {
			return "", nil, fmt.Errorf("عبارت فیلتر کنار || خالی است")
		}

		andParts := strings.Split(group, "&&")
		var andClauses []string

		for _, cond := range andParts {
			clause, args, err := parseSingleCondition(cond)
			if err != nil {
				return "", nil, err
			}
			if clause != "" {
				andClauses = append(andClauses, clause)
				allArgs = append(allArgs, args...)
			}
		}

		if len(andClauses) > 0 {
			if len(andClauses) == 1 {
				orClauses = append(orClauses, andClauses[0])
			} else {
				orClauses = append(orClauses, "("+strings.Join(andClauses, " AND ")+")")
			}
		}
	}

	if len(orClauses) == 0 {
		return "", nil, nil
	}

	if len(orClauses) == 1 {
		return orClauses[0], allArgs, nil
	}

	return strings.Join(orClauses, " OR "), allArgs, nil
}

func sanitizeIdentifier(ident string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.' {
			return r
		}
		return -1
	}, ident)
}
