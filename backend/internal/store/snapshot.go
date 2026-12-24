package store

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
)

// Snapshot writes a consistent copy of the database to file, for backups.
// Sign-in sessions are dropped from the copy: a restored server signs
// everyone in again, and a stolen backup holds no live session.
//
// The copy is written once. secure_delete zeroes the dropped rows in place,
// so they can't be read back from free pages, without a second VACUUM that
// would rewrite the whole file again and hold it in memory to do so.
func (s *Store) Snapshot(file string) error {
	_ = os.Remove(file)
	if _, err := s.db.Exec(`VACUUM INTO ?`, file); err != nil {
		return err
	}
	// The container's file system is read-only with no /tmp, so scratch
	// space stays in memory; the changes here are small.
	cp, err := sql.Open("sqlite", "file:"+strings.ReplaceAll(file, "?", "%3F")+"?_pragma=temp_store(memory)&_pragma=secure_delete(on)")
	if err != nil {
		return err
	}
	defer cp.Close()
	cp.SetMaxOpenConns(1)
	for _, q := range []string{`DELETE FROM sessions`, `UPDATE account SET totp_pending = ''`} {
		if _, err := cp.Exec(q); err != nil {
			return err
		}
	}
	if err := cp.Close(); err != nil {
		return err
	}
	return os.Chmod(file, 0o600)
}

// ChangeStamp returns a value that changes whenever the database is written:
// the rows changed on its connection plus the size and modification time of
// the database and its write-ahead log. Equal stamps mean nothing was written
// in between, so a backup can skip taking another snapshot.
func (s *Store) ChangeStamp() (string, error) {
	var changes int64
	if err := s.db.QueryRow(`SELECT total_changes()`).Scan(&changes); err != nil {
		return "", err
	}
	stamp := fmt.Sprint(changes)
	for _, f := range []string{s.file, s.file + "-wal"} {
		fi, err := os.Stat(f)
		switch {
		case err == nil:
			stamp += fmt.Sprintf("|%d:%d", fi.Size(), fi.ModTime().UnixNano())
		case os.IsNotExist(err):
			stamp += "|-"
		default:
			return "", err
		}
	}
	return stamp, nil
}
