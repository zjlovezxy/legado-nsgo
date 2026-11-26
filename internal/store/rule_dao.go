package store

import "legado-nsgo/internal/model"

// ReplaceRules lists purification rules in application order.
func (s *Store) ReplaceRules() ([]model.ReplaceRule, error) {
	rows, err := s.db.Query(`SELECT id, name, rule_group, pattern, replacement, scope, is_regex,
		is_enabled, order_idx FROM replace_rules ORDER BY order_idx ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ReplaceRule
	for rows.Next() {
		var r model.ReplaceRule
		var isRegex, enabled int
		if err := rows.Scan(&r.Id, &r.Name, &r.Group, &r.Pattern, &r.Replacement, &r.Scope,
			&isRegex, &enabled, &r.OrderIdx); err != nil {
			return nil, err
		}
		r.IsRegex = isRegex != 0
		r.IsEnabled = enabled != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveReplaceRule inserts or updates a purification rule.
func (s *Store) SaveReplaceRule(r model.ReplaceRule) (int64, error) {
	isRegex, enabled := 0, 0
	if r.IsRegex {
		isRegex = 1
	}
	if r.IsEnabled {
		enabled = 1
	}
	if r.Id == 0 {
		res, err := s.db.Exec(`INSERT INTO replace_rules(name, rule_group, pattern, replacement,
			scope, is_regex, is_enabled, order_idx) VALUES(?,?,?,?,?,?,?,?)`,
			r.Name, r.Group, r.Pattern, r.Replacement, r.Scope, isRegex, enabled, r.OrderIdx)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	_, err := s.db.Exec(`UPDATE replace_rules SET name=?, rule_group=?, pattern=?, replacement=?,
		scope=?, is_regex=?, is_enabled=?, order_idx=? WHERE id=?`,
		r.Name, r.Group, r.Pattern, r.Replacement, r.Scope, isRegex, enabled, r.OrderIdx, r.Id)
	return r.Id, err
}

// DeleteReplaceRule removes a rule.
func (s *Store) DeleteReplaceRule(id int64) error {
	_, err := s.db.Exec(`DELETE FROM replace_rules WHERE id=?`, id)
	return err
}

// TxtTocRules lists local TXT chapter rules.
func (s *Store) TxtTocRules() ([]model.TxtTocRule, error) {
	rows, err := s.db.Query(`SELECT id, name, rule, example, enabled, serial FROM txt_toc_rules
		ORDER BY serial ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.TxtTocRule
	for rows.Next() {
		var r model.TxtTocRule
		var enabled int
		if err := rows.Scan(&r.Id, &r.Name, &r.Rule, &r.Example, &enabled, &r.Serial); err != nil {
			return nil, err
		}
		r.Enabled = enabled != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveTxtTocRule inserts or updates a TXT chapter rule.
func (s *Store) SaveTxtTocRule(r model.TxtTocRule) (int64, error) {
	enabled := 0
	if r.Enabled {
		enabled = 1
	}
	if r.Id == 0 {
		res, err := s.db.Exec(`INSERT INTO txt_toc_rules(name, rule, example, enabled, serial)
			VALUES(?,?,?,?,?)`, r.Name, r.Rule, r.Example, enabled, r.Serial)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	_, err := s.db.Exec(`UPDATE txt_toc_rules SET name=?, rule=?, example=?, enabled=?, serial=?
		WHERE id=?`, r.Name, r.Rule, r.Example, enabled, r.Serial, r.Id)
	return r.Id, err
}

// DeleteTxtTocRule removes a TXT chapter rule.
func (s *Store) DeleteTxtTocRule(id int64) error {
	_, err := s.db.Exec(`DELETE FROM txt_toc_rules WHERE id=?`, id)
	return err
}

// HttpTTSEngines lists listen engines.
func (s *Store) HttpTTSEngines() ([]model.HttpTTS, error) {
	rows, err := s.db.Query(`SELECT id, name, url, content_type, concurrent_rate, login_url,
		header, charset FROM http_tts ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.HttpTTS
	for rows.Next() {
		var e model.HttpTTS
		if err := rows.Scan(&e.Id, &e.Name, &e.Url, &e.ContentType, &e.ConcurrentRate,
			&e.LoginUrl, &e.Header, &e.Charset); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SaveHttpTTS inserts or updates a listen engine.
func (s *Store) SaveHttpTTS(e model.HttpTTS) (int64, error) {
	if e.Id == 0 {
		res, err := s.db.Exec(`INSERT INTO http_tts(name, url, content_type, concurrent_rate,
			login_url, header, charset) VALUES(?,?,?,?,?,?,?)`,
			e.Name, e.Url, e.ContentType, e.ConcurrentRate, e.LoginUrl, e.Header, e.Charset)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	_, err := s.db.Exec(`UPDATE http_tts SET name=?, url=?, content_type=?, concurrent_rate=?,
		login_url=?, header=?, charset=? WHERE id=?`,
		e.Name, e.Url, e.ContentType, e.ConcurrentRate, e.LoginUrl, e.Header, e.Charset, e.Id)
	return e.Id, err
}

// DeleteHttpTTS removes a listen engine.
func (s *Store) DeleteHttpTTS(id int64) error {
	_, err := s.db.Exec(`DELETE FROM http_tts WHERE id=?`, id)
	return err
}
