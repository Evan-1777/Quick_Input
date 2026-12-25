package store

import (
	"fmt"
	"testing"
)

func seedBenchStore(b *testing.B, count int) (*Store, []int64, []int64) {
	b.Helper()
	st, err := NewStore(":memory:")
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	b.Cleanup(func() { st.Close() })

	var groupIDs, tagIDs []int64
	for i := 0; i < 6; i++ {
		g, err := st.SaveGroup(0, fmt.Sprintf("分组%d", i))
		if err != nil {
			b.Fatalf("SaveGroup: %v", err)
		}
		groupIDs = append(groupIDs, g.ID)
	}
	for i := 0; i < 8; i++ {
		t, err := st.SaveTag(0, fmt.Sprintf("tag-%d", i))
		if err != nil {
			b.Fatalf("SaveTag: %v", err)
		}
		tagIDs = append(tagIDs, t.ID)
	}
	snippetIDs := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		gid := groupIDs[i%len(groupIDs)]
		sn, err := st.SaveSnippet(SnippetInput{
			Title:   fmt.Sprintf("模板 %03d", i),
			Content: fmt.Sprintf("你好 {{姓名}}，今天是 {{date}}，这是第 %d 条常用回复模板。", i),
			GroupID: &gid,
			TagIDs:  []int64{tagIDs[i%len(tagIDs)], tagIDs[(i+2)%len(tagIDs)]},
		})
		if err != nil {
			b.Fatalf("SaveSnippet: %v", err)
		}
		snippetIDs = append(snippetIDs, sn.ID)
	}
	return st, snippetIDs, groupIDs
}

func BenchmarkListSnippets200(b *testing.B) {
	st, _, _ := seedBenchStore(b, 200)
	f := SnippetFilter{GroupScope: "all"}
	for b.Loop() {
		items, err := st.ListSnippets(f)
		if err != nil || len(items) != 200 {
			b.Fatalf("ListSnippets: %v len=%d", err, len(items))
		}
	}
}

func BenchmarkBatchMoveGroup50(b *testing.B) {
	st, ids, gids := seedBenchStore(b, 100)
	sub := ids[:50]
	for i := 0; b.Loop(); i++ {
		gid := gids[i%len(gids)]
		if err := st.BatchMoveGroup(sub, &gid); err != nil {
			b.Fatalf("BatchMoveGroup: %v", err)
		}
	}
}

func BenchmarkReorderSnippets200(b *testing.B) {
	st, ids, _ := seedBenchStore(b, 200)
	for i := 0; b.Loop(); i++ {
		target := ids[10+i%10]
		if err := st.ReorderSnippets([]int64{ids[0]}, &target); err != nil {
			b.Fatalf("ReorderSnippets: %v", err)
		}
	}
}

func BenchmarkListSnippets1000(b *testing.B) {
	st, _, _ := seedBenchStore(b, 1000)
	f := SnippetFilter{GroupScope: "all"}
	for b.Loop() {
		items, err := st.ListSnippets(f)
		if err != nil || len(items) != 1000 {
			b.Fatalf("ListSnippets: %v len=%d", err, len(items))
		}
	}
}
