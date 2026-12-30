package agents

import (
	"os"
	"strings"
)

// writeCodexInstructions writes next to path when it differs from existing.
// A nil existing means the file is new; otherwise the file must still hold
// that text for the write to succeed.
func writeCodexInstructions(path string, existing *string, next string) error {
	var text string
	if existing != nil {
		text = *existing
		if next == text {
			return nil
		}
	}
	return WriteText(path, next, WriteOptions{Expected: ExpectText(text, existing != nil)})
}

// removeCodexInstructions strips the AstrLink debug guard from the Codex
// CLAUDE.md file for home and removes the file entirely when it becomes empty
// and AstrLink created it. When includeDebug is false it is a no-op.
func removeCodexInstructions(home Home, record hostGuardRecord, includeDebug bool) error {
	if !includeDebug {
		return nil
	}
	path := codexAgentsPath(home)
	raw, ok, err := ReadOptional(path)
	if err != nil || !ok {
		return err
	}
	next := RemoveCodexAgentsGuard(raw)
	if next == raw {
		return nil
	}
	created := record.Codex != nil && record.Codex.CreatedFile
	if created && strings.TrimSpace(next) == "" {
		return clearCodexInstructions(path, raw, next)
	}
	return writeCodexInstructions(path, &raw, next)
}

// A user may have moved the file and symlinked it since installation.
// Keep the link and clean its target in that case.
func clearCodexInstructions(path, raw, next string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return writeCodexInstructions(path, &raw, next)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if string(current) != raw {
		return errChanged
	}
	return os.Remove(path)
}
