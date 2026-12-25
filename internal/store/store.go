// Package store 负责预设文本、分组与标签的本地持久化。
// 所有写操作在单事务内完成，SQLite 以单连接运行并强制外键约束。
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	// ErrDuplicateName 表示分组或标签名称与既有记录冲突（大小写不敏感）。
	ErrDuplicateName = errors.New("名称已存在")
	// ErrInvalidInput 表示写入参数为空。
	ErrInvalidInput = errors.New("输入参数不能为空")
)

const (
	SettingHotkey               = "hotkey"
	SettingOverlayShowUngrouped = "overlay_show_ungrouped"

	snippetSelect = `SELECT s.id, s.title, s.content, s.group_id FROM snippets s`
)

// Group 是预设文本的单选归属分组，Name 全库唯一。
type Group struct {
	ID   int64
	Name string
}

// Tag 是预设文本的多选标签，Name 全库唯一。
type Tag struct {
	ID   int64
	Name string
}

// Snippet 是一条预设文本。GroupID 为 nil 表示未分组。
type Snippet struct {
	ID        int64
	Title     string
	Content   string
	GroupID   *int64
	GroupName string
	Tags      []Tag
}

// SnippetFilter 描述列表查询条件。TagIDs 之间为交集关系。
type SnippetFilter struct {
	Keyword    string
	GroupScope string
	GroupID    *int64
	TagIDs     []int64
}

// SnippetInput 是新建与编辑预设文本的入参。ID 为 0 表示新建。
type SnippetInput struct {
	ID      int64
	Title   string
	Content string
	GroupID *int64
	TagIDs  []int64
}

// Store 持有数据库句柄。
type Store struct {
	db *sql.DB
}

var schema = []string{
	`CREATE TABLE IF NOT EXISTS groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE COLLATE NOCASE,
		created_at TEXT NOT NULL,
		position INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE COLLATE NOCASE,
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS snippets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		group_id INTEGER REFERENCES groups(id) ON DELETE SET NULL,
		updated_at TEXT NOT NULL,
		position INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS snippet_tags (
		snippet_id INTEGER NOT NULL REFERENCES snippets(id) ON DELETE CASCADE,
		tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
		PRIMARY KEY (snippet_id, tag_id)
	)`,
	`CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,
}

var indexes = []string{
	`CREATE INDEX IF NOT EXISTS idx_snippets_group_id ON snippets(group_id)`,
	`CREATE INDEX IF NOT EXISTS idx_snippets_position ON snippets(position, id)`,
	`CREATE INDEX IF NOT EXISTS idx_groups_position ON groups(position, id)`,
	`CREATE INDEX IF NOT EXISTS idx_snippet_tags_tag_id ON snippet_tags(tag_id)`,
}

// NewStore 打开（必要时创建）数据库并保证表结构与索引就绪。
func NewStore(dbPath string) (*Store, error) {
	inMemory := dbPath == ":memory:"
	if !inMemory && !strings.HasPrefix(dbPath, "file:") {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("创建数据库目录: %w", err)
			}
		}
	}

	pragmas := "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=temp_store(MEMORY)"
	if !inMemory {
		pragmas += "&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	}
	sep := "?"
	if strings.Contains(dbPath, "?") {
		sep = "&"
	}
	db, err := sql.Open("sqlite", dbPath+sep+pragmas)
	if err != nil {
		return nil, fmt.Errorf("打开数据库: %w", err)
	}
	// 单连接保证 :memory: 库表可见，并让 DSN 中的外键开关对所有查询生效。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	fail := func(step string, err error) (*Store, error) {
		db.Close()
		return nil, fmt.Errorf("%s: %w", step, err)
	}
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return fail("初始化表结构", err)
		}
	}
	if err := ensurePosition(db, "snippets", "updated_at DESC, id DESC"); err != nil {
		return fail("初始化表结构", err)
	}
	if err := ensurePosition(db, "groups", "name COLLATE NOCASE, id"); err != nil {
		return fail("初始化表结构", err)
	}
	for _, stmt := range indexes {
		if _, err := db.Exec(stmt); err != nil {
			return fail("初始化索引", err)
		}
	}
	return &Store{db: db}, nil
}

// ensurePosition adds a manual-order column to legacy tables and backfills
// the previous display order inside one transaction.
func ensurePosition(db *sql.DB, table, backfillOrder string) error {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	hasPosition := false
	for rows.Next() {
		var (
			cid, notNull, pk int
			name, typ        string
			dflt             sql.NullString
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "position" {
			hasPosition = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if hasPosition {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`ALTER TABLE ` + table + ` ADD COLUMN position INTEGER NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	ids, err := queryIDs(tx, `SELECT id FROM `+table+` ORDER BY `+backfillOrder)
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`UPDATE ` + table + ` SET position = ? WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for position, id := range ids {
		if _, err := stmt.Exec(position, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func queryIDs(tx *sql.Tx, query string) ([]int64, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Close 关闭数据库连接。
func (s *Store) Close() error { return s.db.Close() }

// GetSetting 读取键值设置；键不存在时返回空串。
func (s *Store) GetSetting(key string) (string, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

// SetSetting 写入或覆盖键值设置。
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}

// ListGroups 返回全部按手动顺序排序的分组。
func (s *Store) ListGroups() ([]Group, error) {
	rows, err := s.db.Query(`SELECT id, name FROM groups ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

// SaveGroup 新建（id == 0）或重命名分组。
func (s *Store) SaveGroup(id int64, name string) (Group, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Group{}, ErrInvalidInput
	}
	var g Group
	var err error
	if id > 0 {
		err = s.db.QueryRow(
			`UPDATE groups SET name = ? WHERE id = ? RETURNING id, name`,
			name, id,
		).Scan(&g.ID, &g.Name)
	} else {
		// Groups append to the end so a new one never disturbs an arranged menu.
		err = s.db.QueryRow(
			`INSERT INTO groups (name, created_at, position)
			 VALUES (?, ?, (SELECT COALESCE(MAX(position), -1) + 1 FROM groups))
			 RETURNING id, name`,
			name, now(),
		).Scan(&g.ID, &g.Name)
	}
	return g, mapErr(err)
}

// DeleteGroup 删除分组，其下预设文本由外键 ON DELETE SET NULL 重置为未分组。
func (s *Store) DeleteGroup(id int64) error {
	_, err := s.db.Exec(`DELETE FROM groups WHERE id = ?`, id)
	return err
}

// ListTags 返回全部按名称排序的标签。
func (s *Store) ListTags() ([]Tag, error) {
	rows, err := s.db.Query(`SELECT id, name FROM tags ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := []Tag{}
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// SaveTag 新建（id == 0）或重命名标签。
func (s *Store) SaveTag(id int64, name string) (Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Tag{}, ErrInvalidInput
	}
	var t Tag
	var err error
	if id > 0 {
		err = s.db.QueryRow(
			`UPDATE tags SET name = ? WHERE id = ? RETURNING id, name`,
			name, id,
		).Scan(&t.ID, &t.Name)
	} else {
		err = s.db.QueryRow(
			`INSERT INTO tags (name, created_at) VALUES (?, ?) RETURNING id, name`,
			name, now(),
		).Scan(&t.ID, &t.Name)
	}
	return t, mapErr(err)
}

// DeleteTag 删除标签，关联记录由外键级联清理。
func (s *Store) DeleteTag(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tags WHERE id = ?`, id)
	return err
}

// ListSnippets 按关键字、分组归属与标签交集联合过滤，并在单次查询中回填全部标签。
func (s *Store) ListSnippets(f SnippetFilter) ([]Snippet, error) {
	var where []string
	var args []any

	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		where = append(where, "(s.title LIKE ? OR s.content LIKE ?)")
		args = append(args, like, like)
	}
	switch f.GroupScope {
	case "ungrouped":
		where = append(where, "s.group_id IS NULL")
	case "group":
		if f.GroupID == nil {
			return nil, ErrInvalidInput
		}
		where = append(where, "s.group_id = ?")
		args = append(args, *f.GroupID)
	}
	if tagIDs := uniqueIDs(f.TagIDs); len(tagIDs) > 0 {
		where = append(where, fmt.Sprintf(
			"(SELECT COUNT(DISTINCT st.tag_id) FROM snippet_tags st WHERE st.snippet_id = s.id AND st.tag_id IN (%s)) = ?",
			placeholders(len(tagIDs)),
		))
		args = append(args, idArgs(tagIDs)...)
		args = append(args, len(tagIDs))
	}

	query := snippetSelect
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY s.position, s.id"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	snippets := make([]Snippet, 0, 32)
	var groupVals []int64
	var groupSlots []int
	var sn Snippet
	var gid sql.NullInt64
	for rows.Next() {
		sn = Snippet{}
		gid = sql.NullInt64{}
		if err := rows.Scan(&sn.ID, &sn.Title, &sn.Content, &gid); err != nil {
			rows.Close()
			return nil, err
		}
		if gid.Valid {
			groupSlots = append(groupSlots, len(snippets))
			groupVals = append(groupVals, gid.Int64)
		}
		snippets = append(snippets, sn)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// Backfill GroupID pointers and shared GroupName strings in one pass without
	// a SQL JOIN or per-row columnText allocations.
	if len(groupSlots) > 0 {
		groups, err := s.ListGroups()
		if err != nil {
			return nil, err
		}
		groupNames := make(map[int64]string, len(groups))
		for _, g := range groups {
			groupNames[g.ID] = g.Name
		}
		for j, idx := range groupSlots {
			snippets[idx].GroupID = &groupVals[j]
			snippets[idx].GroupName = groupNames[groupVals[j]]
		}
	}

	if len(snippets) == 0 {
		return snippets, nil
	}
	if err := s.hydrateTags(snippets); err != nil {
		return nil, err
	}
	return snippets, nil
}

// hydrateTags loads tags once (already ordered by name COLLATE NOCASE), scans
// snippet_tags without a SQL JOIN/sort, packs every snippet's tags into one
// contiguous backing slice, and sorts each snippet's slice by tag order index.
func (s *Store) hydrateTags(snippets []Snippet) error {
	tags, err := s.ListTags()
	if err != nil || len(tags) == 0 {
		return err
	}
	tagPos := make(map[int64]int, len(tags))
	for i, t := range tags {
		tagPos[t.ID] = i
	}
	index := make(map[int64]int, len(snippets))
	for i := range snippets {
		index[snippets[i].ID] = i
		snippets[i].Tags = nil
	}

	query := `SELECT snippet_id, tag_id FROM snippet_tags`
	var args []any
	if len(snippets) < 32 {
		args = make([]any, len(snippets))
		for i := range snippets {
			args[i] = snippets[i].ID
		}
		query += ` WHERE snippet_id IN (` + placeholders(len(snippets)) + `)`
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	type tagPair struct {
		sIdx int
		tIdx int
	}
	pairs := make([]tagPair, 0, len(snippets)*2)
	counts := make([]int, len(snippets))
	var sid, tid int64
	for rows.Next() {
		if err := rows.Scan(&sid, &tid); err != nil {
			return err
		}
		if sIdx, ok := index[sid]; ok {
			if tIdx, ok := tagPos[tid]; ok {
				pairs = append(pairs, tagPair{sIdx: sIdx, tIdx: tIdx})
				counts[sIdx]++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(pairs) == 0 {
		return nil
	}

	backing := make([]Tag, len(pairs))
	cur := 0
	for i, n := range counts {
		if n > 0 {
			snippets[i].Tags = backing[cur : cur : cur+n]
			cur += n
		}
	}
	for _, pr := range pairs {
		dst := snippets[pr.sIdx].Tags
		t := tags[pr.tIdx]
		// Insertion sort in place by tagPos (which equals name COLLATE NOCASE order).
		pos := len(dst)
		dst = append(dst, t)
		for pos > 0 && tagPos[dst[pos-1].ID] > pr.tIdx {
			dst[pos] = dst[pos-1]
			pos--
		}
		dst[pos] = t
		snippets[pr.sIdx].Tags = dst
	}
	return nil
}

// GetSnippetByID 读取单条预设文本的完整内容。
func (s *Store) GetSnippetByID(id int64) (Snippet, error) {
	var sn Snippet
	var gid sql.NullInt64
	if err := s.db.QueryRow(
		`SELECT s.id, s.title, s.content, s.group_id, COALESCE(g.name, '')
		 FROM snippets s LEFT JOIN groups g ON g.id = s.group_id WHERE s.id = ?`,
		id,
	).Scan(&sn.ID, &sn.Title, &sn.Content, &gid, &sn.GroupName); err != nil {
		return Snippet{}, err
	}
	if gid.Valid {
		v := gid.Int64
		sn.GroupID = &v
	}
	one := []Snippet{sn}
	if err := s.hydrateTags(one); err != nil {
		return Snippet{}, err
	}
	return one[0], nil
}

// SaveSnippet 在单事务内写入预设文本并全量替换标签绑定。
func (s *Store) SaveSnippet(in SnippetInput) (Snippet, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" || strings.TrimSpace(in.Content) == "" {
		return Snippet{}, ErrInvalidInput
	}

	tx, err := s.db.Begin()
	if err != nil {
		return Snippet{}, err
	}
	defer tx.Rollback()

	id, ts := in.ID, now()
	if id > 0 {
		res, err := tx.Exec(`UPDATE snippets SET title = ?, content = ?, group_id = ?, updated_at = ? WHERE id = ?`,
			title, in.Content, in.GroupID, ts, id)
		if err != nil {
			return Snippet{}, mapErr(err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return Snippet{}, sql.ErrNoRows
		}
	} else {
		// New snippets go above the current top: MIN - 1 keeps "newest first".
		res, err := tx.Exec(
			`INSERT INTO snippets (title, content, group_id, updated_at, position)
			 VALUES (?, ?, ?, ?, (SELECT COALESCE(MIN(position), 0) - 1 FROM snippets))`,
			title, in.Content, in.GroupID, ts,
		)
		if err != nil {
			return Snippet{}, mapErr(err)
		}
		id, _ = res.LastInsertId()
	}

	if _, err := tx.Exec(`DELETE FROM snippet_tags WHERE snippet_id = ?`, id); err != nil {
		return Snippet{}, err
	}
	if err := execTagPairs(tx, `INSERT OR IGNORE INTO snippet_tags (snippet_id, tag_id) VALUES (?, ?)`, []int64{id}, uniqueIDs(in.TagIDs)); err != nil {
		return Snippet{}, err
	}
	if err := tx.Commit(); err != nil {
		return Snippet{}, err
	}
	return s.GetSnippetByID(id)
}

// DeleteSnippets 删除多条预设文本，标签关联由外键级联清理。
func (s *Store) DeleteSnippets(ids []int64) error {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM snippets WHERE id IN (`+placeholders(len(ids))+`)`, idArgs(ids)...)
	return err
}

// ReorderSnippets moves snippet ids in front of before (nil: to the end).
func (s *Store) ReorderSnippets(ids []int64, before *int64) error {
	return s.reorder("snippets", ids, before)
}

// ReorderGroups moves group ids in front of before (nil: to the end).
func (s *Store) ReorderGroups(ids []int64, before *int64) error {
	return s.reorder("groups", ids, before)
}

// reorder moves ids in front of before (nil: to the end) and writes back
// only rows whose position changed.
func (s *Store) reorder(table string, ids []int64, before *int64) error {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT id, position FROM ` + table + ` ORDER BY position, id`)
	if err != nil {
		return err
	}
	type rowPos struct {
		id  int64
		pos int
	}
	var all []rowPos
	for rows.Next() {
		var rp rowPos
		if err := rows.Scan(&rp.id, &rp.pos); err != nil {
			rows.Close()
			return err
		}
		all = append(all, rp)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	oldPos := make(map[int64]int, len(all))
	rest := make([]int64, 0, len(all))
	for _, rp := range all {
		oldPos[rp.id] = rp.pos
		if !slices.Contains(ids, rp.id) {
			rest = append(rest, rp.id)
		}
	}
	at := len(rest)
	if before != nil {
		if idx := slices.Index(rest, *before); idx >= 0 {
			at = idx
		}
	}
	final := make([]int64, 0, len(all))
	final = append(final, rest[:at]...)
	final = append(final, ids...)
	final = append(final, rest[at:]...)

	var stmt *sql.Stmt
	for position, id := range final {
		if oldPos[id] == position {
			continue
		}
		if stmt == nil {
			stmt, err = tx.Prepare(`UPDATE ` + table + ` SET position = ? WHERE id = ?`)
			if err != nil {
				return err
			}
			defer stmt.Close()
		}
		if _, err := stmt.Exec(position, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// BatchMoveGroup 在单语句内将多条预设文本移入同一分组（nil 表示未分组）。
func (s *Store) BatchMoveGroup(snippetIDs []int64, groupID *int64) error {
	snippetIDs = uniqueIDs(snippetIDs)
	if len(snippetIDs) == 0 {
		return nil
	}
	args := make([]any, 0, len(snippetIDs)+2)
	args = append(args, groupID, now())
	args = append(args, idArgs(snippetIDs)...)
	_, err := s.db.Exec(
		`UPDATE snippets SET group_id = ?, updated_at = ? WHERE id IN (`+placeholders(len(snippetIDs))+`)`,
		args...,
	)
	return mapErr(err)
}

// BatchUpdateTags 在单事务内批量绑定与解绑标签。
func (s *Store) BatchUpdateTags(snippetIDs, addTagIDs, removeTagIDs []int64) error {
	snippetIDs = uniqueIDs(snippetIDs)
	addTagIDs = uniqueIDs(addTagIDs)
	removeTagIDs = uniqueIDs(removeTagIDs)
	if len(snippetIDs) == 0 || (len(addTagIDs) == 0 && len(removeTagIDs) == 0) {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := execTagPairs(tx, `INSERT OR IGNORE INTO snippet_tags (snippet_id, tag_id) VALUES (?, ?)`, snippetIDs, addTagIDs); err != nil {
		return err
	}
	if err := execTagPairs(tx, `DELETE FROM snippet_tags WHERE snippet_id = ? AND tag_id = ?`, snippetIDs, removeTagIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func execTagPairs(tx *sql.Tx, query string, snippetIDs, tagIDs []int64) error {
	if len(snippetIDs) == 0 || len(tagIDs) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, sid := range snippetIDs {
		for _, tid := range tagIDs {
			if _, err := stmt.Exec(sid, tid); err != nil {
				return mapErr(err)
			}
		}
	}
	return nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrDuplicateName
	}
	return err
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}

func idArgs(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

// ponytail: O(n^2) dedup fits typical snippet batches (<200 IDs); switch to a map if bulk sizes grow.
func uniqueIDs(ids []int64) []int64 {
	if len(ids) <= 1 {
		return ids
	}
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(result, id) {
			result = append(result, id)
		}
	}
	return result
}
