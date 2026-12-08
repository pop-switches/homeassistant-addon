package store

import (
	"fmt"
	"time"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

var logEpoch = time.Date(2026, 1, 2, 3, 4, 5, 123_000_000, time.UTC)

func logEntry(seq int64, msg string) model.LogEntry {
	return model.LogEntry{
		Seq:      seq,
		UptimeMs: seq * 1000,
		Level:    "info",
		Message:  msg,
		Time:     logEpoch.Add(time.Duration(seq) * time.Second),
	}
}

func (s *SQLiteSuite) TestAppendAndListLogs() {
	n, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "a"), logEntry(2, "b")})
	s.Require().NoError(err)
	s.Equal(2, n)

	got, err := s.store.ListLogs(s.ctx, "kitchen")
	s.Require().NoError(err)
	s.Equal([]model.LogEntry{logEntry(1, "a"), logEntry(2, "b")}, got)
}

func (s *SQLiteSuite) TestListLogsUnknownSwitchIsEmpty() {
	got, err := s.store.ListLogs(s.ctx, "nobody")
	s.Require().NoError(err)
	s.NotNil(got)
	s.Empty(got)
}

func (s *SQLiteSuite) TestAppendLogsEmptyBatch() {
	n, err := s.store.AppendLogs(s.ctx, "kitchen", nil)
	s.Require().NoError(err)
	s.Zero(n)
}

func (s *SQLiteSuite) TestAppendLogsIgnoresDuplicates() {
	_, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)

	// A resend, with a different estimated time, plus one new entry
	resent := logEntry(1, "a")
	resent.Time = resent.Time.Add(time.Hour)

	n, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{resent, logEntry(2, "b")})
	s.Require().NoError(err)
	s.Equal(1, n)

	got, err := s.store.ListLogs(s.ctx, "kitchen")
	s.Require().NoError(err)
	s.Equal([]model.LogEntry{logEntry(1, "a"), logEntry(2, "b")}, got)
}

func (s *SQLiteSuite) TestAppendLogsDuplicatesWithinBatch() {
	n, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "a"), logEntry(1, "a")})
	s.Require().NoError(err)
	s.Equal(1, n)
}

func (s *SQLiteSuite) TestAppendLogsAcceptsReusedSeqWithDifferentContent() {
	// A device that loses its log file restarts seq at 1
	_, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "before wipe")})
	s.Require().NoError(err)

	n, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "after wipe")})
	s.Require().NoError(err)
	s.Equal(1, n)
}

func (s *SQLiteSuite) TestAppendLogsTrimsToMax() {
	total := MaxLogEntries + 20

	var batch []model.LogEntry
	for i := 1; i <= total; i++ {
		batch = append(batch, logEntry(int64(i), fmt.Sprintf("msg %d", i)))
	}

	n, err := s.store.AppendLogs(s.ctx, "kitchen", batch)
	s.Require().NoError(err)
	s.Equal(total, n)

	got, err := s.store.ListLogs(s.ctx, "kitchen")
	s.Require().NoError(err)
	s.Require().Len(got, MaxLogEntries)
	s.Equal(int64(total-MaxLogEntries+1), got[0].Seq, "oldest entries are dropped")
	s.Equal(int64(total), got[len(got)-1].Seq)
}

func (s *SQLiteSuite) TestLogsAreIsolatedBySwitch() {
	_, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)

	// Same entry from another switch is not a duplicate
	n, err := s.store.AppendLogs(s.ctx, "garage", []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)
	s.Equal(1, n)

	got, err := s.store.ListLogs(s.ctx, "garage")
	s.Require().NoError(err)
	s.Len(got, 1)
}

func (s *SQLiteSuite) TestLogsAcceptUnconfiguredSwitchAndSurviveConfigReplace() {
	s.seed()

	_, err := s.store.AppendLogs(s.ctx, "not-in-config", []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)

	s.Require().NoError(s.store.ReplaceConfig(s.ctx, sampleConfig()))

	got, err := s.store.ListLogs(s.ctx, "not-in-config")
	s.Require().NoError(err)
	s.Len(got, 1)
}

func (s *SQLiteSuite) TestLogsHostileSwitchNames() {
	name := "'; DROP TABLE logs; --/../../etc/passwd"

	_, err := s.store.AppendLogs(s.ctx, name, []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)

	got, err := s.store.ListLogs(s.ctx, name)
	s.Require().NoError(err)
	s.Len(got, 1)
}

func (s *SQLiteSuite) TestLogsPersistAcrossReopen() {
	_, err := s.store.AppendLogs(s.ctx, "kitchen", []model.LogEntry{logEntry(1, "a")})
	s.Require().NoError(err)
	s.Require().NoError(s.store.Close())

	s.store = s.open()

	got, err := s.store.ListLogs(s.ctx, "kitchen")
	s.Require().NoError(err)
	s.Equal([]model.LogEntry{logEntry(1, "a")}, got)
}
