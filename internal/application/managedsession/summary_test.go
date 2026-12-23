package managedsession

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func summaryTestRecord(sessionID string) SummaryRecord {
	return SummaryRecord{
		SummaryVersion:        SummaryRecordVersion,
		SummaryID:             "summary_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		SessionID:             sessionID,
		TurnID:                mutationTestTurnID,
		RunID:                 mutationTestRunID,
		RangeStartSeq:         1,
		RangeEndSeq:           4,
		CompactedRangeDigest:  "sha256:range",
		PolicyKeepRecentTurns: 2,
		CreatedAt:             time.Date(2026, 8, 14, 0, 0, 0, 0, time.UTC),
	}
}

// summaries.jsonl 只由迁移前的 API Turn 写入；这些测试锁定历史文件仍可读取并校验。
func writeHistoricalSummaries(t *testing.T, store *Store, records ...SummaryRecord) {
	t.Helper()
	var data []byte
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		data = append(append(data, line...), '\n')
	}
	path := filepath.Join(store.sessionDir(mutationTestSessionID), "summaries.jsonl")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestHistoricalSummariesRemainReadableAndValidated(t *testing.T) {
	store := newMutationTestStore(t, t.TempDir())
	seedMutationTestSession(t, store, false)

	if records, err := store.summaries(mutationTestSessionID); err != nil {
		t.Fatalf("summaries on absent file: %v", err)
	} else if len(records) != 0 {
		t.Fatalf("expected no summaries, got %d", len(records))
	}

	record := summaryTestRecord(mutationTestSessionID)
	writeHistoricalSummaries(t, store, record)
	records, err := store.summaries(mutationTestSessionID)
	if err != nil {
		t.Fatalf("summaries read: %v", err)
	}
	if len(records) != 1 || records[0].SummaryID != record.SummaryID ||
		records[0].RangeStartSeq != 1 || records[0].RangeEndSeq != 4 ||
		records[0].CompactedRangeDigest != record.CompactedRangeDigest {
		t.Fatalf("round-trip lost fields: %#v", records)
	}
	if err := store.validateSessionRootLayout(mutationTestSessionID); err != nil {
		t.Fatalf("summaries.jsonl not allowed by root layout: %v", err)
	}
	if err := store.validateSummaryFacts(mutationTestSessionID); err != nil {
		t.Fatalf("validateSummaryFacts: %v", err)
	}
}

func TestHistoricalSummariesRejectInvalidRecord(t *testing.T) {
	store := newMutationTestStore(t, t.TempDir())
	seedMutationTestSession(t, store, false)

	bad := summaryTestRecord(mutationTestSessionID)
	bad.SummaryVersion = 5
	writeHistoricalSummaries(t, store, bad)
	if err := store.validateSummaryFacts(mutationTestSessionID); err == nil {
		t.Fatal("invalid historical summary was accepted")
	}
}

func TestValidateSummaryRecordRejectsBadRecords(t *testing.T) {
	good := summaryTestRecord(mutationTestSessionID)
	cases := []struct {
		name   string
		mutate func(SummaryRecord) SummaryRecord
	}{
		{"wrong version", func(r SummaryRecord) SummaryRecord { r.SummaryVersion = 99; return r }},
		{"empty summary id", func(r SummaryRecord) SummaryRecord { r.SummaryID = ""; return r }},
		{"empty session id", func(r SummaryRecord) SummaryRecord { r.SessionID = ""; return r }},
		{"zero range end", func(r SummaryRecord) SummaryRecord { r.RangeEndSeq = 0; return r }},
		{"inverted range", func(r SummaryRecord) SummaryRecord { r.RangeStartSeq = 10; r.RangeEndSeq = 5; return r }},
		{"missing compacted digest", func(r SummaryRecord) SummaryRecord { r.CompactedRangeDigest = ""; return r }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateSummaryRecord(tc.mutate(good)); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if err := validateSummaryRecord(good); err != nil {
		t.Fatalf("good record rejected: %v", err)
	}
}
